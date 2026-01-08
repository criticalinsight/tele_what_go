package safety

import (
	"errors"
	"fmt"
	"math/rand"
	"sync"
	"sync/atomic"
	"time"
)

type ActionType string

const (
	ActionStatus ActionType = "status"
	ActionDM     ActionType = "dm"
	ActionGroup  ActionType = "group"
	ActionMedia  ActionType = "media"
)

// SafetyConfig defines the limits for various actions
type SafetyConfig struct {
	MaxStatusPerDay   int32         `json:"max_status_per_day"`
	MinStatusInterval time.Duration `json:"min_status_interval"`
	DMBurst           int32         `json:"dm_burst"`
	DMRefillRate      time.Duration `json:"dm_refill_rate"`
	GroupMaxPerMin    int32         `json:"group_max_per_min"`
	MaxMediaMBPerHour int64         `json:"max_media_mb_per_hour"`
	EmergencyCoolDown time.Duration `json:"emergency_cool_down"`
	StatusSleepStart  int           `json:"status_sleep_start"`
	StatusSleepEnd    int           `json:"status_sleep_end"`
}

// SafetyManager governs the outgoing traffic
type SafetyManager struct {
	cfg SafetyConfig
	mu  sync.Mutex

	// Status Tracking
	lastStatusTime time.Time
	statusToday    int32
	lastDayReset   time.Time

	// DM Token Bucket
	dmTokens int32
	lastDM   time.Time

	// Group Tracking
	groupCount   int32
	lastMinReset time.Time

	// Media Tracking
	mediaBytesHour int64
	lastHourReset  time.Time

	// Cool-down State
	errorCount    int32
	coolDownUntil time.Time

	HourlyStats [24]int // Message counts for last 24 hours (index 0 = 0h, 23 = 23h UT)
}

// NewEstablishedAccountConfig returns pre-filled limits for an established account
func NewEstablishedAccountConfig() *SafetyManager {
	return &SafetyManager{
		cfg: SafetyConfig{
			MaxStatusPerDay:   40,
			MinStatusInterval: 60 * time.Second,
			DMBurst:           5,
			DMRefillRate:      5 * time.Second,
			GroupMaxPerMin:    10,
			MaxMediaMBPerHour: 50 * 1024 * 1024, // 50MB
			EmergencyCoolDown: 30 * time.Minute,
			StatusSleepStart:  1, // 01:00 AM
			StatusSleepEnd:    7, // 07:00 AM
		},
		dmTokens:      5,
		lastDayReset:  time.Now(),
		lastMinReset:  time.Now(),
		lastHourReset: time.Now(),
	}
}

// RandomSleep implements jittered sleep
func (s *SafetyManager) RandomSleep(min, max time.Duration) {
	if min >= max {
		time.Sleep(min)
		return
	}
	jitter := time.Duration(rand.Int63n(int64(max - min)))
	time.Sleep(min + jitter)
}

// IsSleepMode checks circadian rhythm
func (s *SafetyManager) IsSleepMode() bool {
	now := time.Now()
	hour := now.Hour()
	if s.cfg.StatusSleepStart < s.cfg.StatusSleepEnd {
		return hour >= s.cfg.StatusSleepStart && hour < s.cfg.StatusSleepEnd
	}
	// Case where sleep crosses midnight (e.g., 22:00 to 06:00)
	return hour >= s.cfg.StatusSleepStart || hour < s.cfg.StatusSleepEnd
}

// TrackError monitors 429/5xx errors
func (s *SafetyManager) TrackError(statusCode int) {
	if statusCode == 429 || (statusCode >= 500 && statusCode < 600) {
		count := atomic.AddInt32(&s.errorCount, 1)
		if count >= 3 {
			s.mu.Lock()
			s.coolDownUntil = time.Now().Add(s.cfg.EmergencyCoolDown)
			s.mu.Unlock()
			atomic.StoreInt32(&s.errorCount, 0)
		}
	} else {
		atomic.StoreInt32(&s.errorCount, 0)
	}
}

// Enforce blocks or errors if limits are exceeded
func (s *SafetyManager) Enforce(action string, mediaSize int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 1. Check Emergency Cool-down
	if time.Now().Before(s.coolDownUntil) {
		return fmt.Errorf("bridge in emergency cool-down until %v", s.coolDownUntil)
	}

	now := time.Now()

	switch ActionType(action) {
	case ActionStatus:
		// Circadian Block
		if s.IsSleepMode() {
			return errors.New("blocked: status updates disabled during sleep hours (01:00-07:00)")
		}

		// Daily Reset
		if now.Sub(s.lastDayReset) > 24*time.Hour {
			s.statusToday = 0
			s.lastDayReset = now
		}

		// Limits
		if s.statusToday >= s.cfg.MaxStatusPerDay {
			return errors.New("limit reached: max 40 status updates per day")
		}
		if now.Sub(s.lastStatusTime) < s.cfg.MinStatusInterval {
			return errors.New("interval too short: min 60s between status updates")
		}

		// Execution Latency (Ghost in the Machine)
		// User requirement: Sleep 2-5 minutes between posts + random variance
		// Note: This blocks the goroutine.
		s.mu.Unlock()
		s.RandomSleep(2*time.Minute, 5*time.Minute)
		s.mu.Lock()

		s.statusToday++
		s.lastStatusTime = time.Now()

	case ActionDM:
		// Refill tokens
		elapsed := now.Sub(s.lastDM)
		newTokens := int32(elapsed / s.cfg.DMRefillRate)
		if newTokens > 0 {
			s.dmTokens += newTokens
			if s.dmTokens > s.cfg.DMBurst {
				s.dmTokens = s.cfg.DMBurst
			}
			s.lastDM = now
		}

		if s.dmTokens <= 0 {
			return errors.New("rate limited: DM token bucket exhausted")
		}

		// Humanization
		minTyping, maxTyping := 1500*time.Millisecond, 3500*time.Millisecond
		if s.IsSleepMode() {
			minTyping *= 2
			maxTyping *= 2
		}

		s.mu.Unlock()
		s.RandomSleep(minTyping, maxTyping)
		s.mu.Lock()

		s.dmTokens--
		s.lastDM = time.Now()

	case ActionGroup:
		// Minute Reset
		if now.Sub(s.lastMinReset) > time.Minute {
			s.groupCount = 0
			s.lastMinReset = now
		}

		if s.groupCount >= s.cfg.GroupMaxPerMin {
			return errors.New("limit reached: max 10 group messages per minute")
		}
		s.groupCount++

	case ActionMedia:
		// Hourly Reset
		if now.Sub(s.lastHourReset) > time.Hour {
			s.mediaBytesHour = 0
			s.lastHourReset = now
		}

		if s.mediaBytesHour+mediaSize > s.cfg.MaxMediaMBPerHour {
			return errors.New("bandwidth limit reached: max 50MB per hour")
		}
		s.mediaBytesHour += mediaSize
	}

	// Track Analytics
	s.HourlyStats[now.Hour()]++

	return nil
}

// UpdateConfig updates the limits dynamically
func (s *SafetyManager) UpdateConfig(newCfg SafetyConfig) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cfg = newCfg
}

// GetConfig returns the current configuration
func (s *SafetyManager) GetConfig() SafetyConfig {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cfg
}

// GetStats returns current usage metrics
func (s *SafetyManager) GetStats() map[string]interface{} {
	s.mu.Lock()
	defer s.mu.Unlock()

	return map[string]interface{}{
		"status_today":  s.statusToday,
		"status_limit":  s.cfg.MaxStatusPerDay,
		"dm_tokens":     s.dmTokens,
		"media_mb_hour": s.mediaBytesHour / (1024 * 1024),
		"cooldown":      !time.Now().After(s.coolDownUntil),
		"sleep_mode":    s.IsSleepMode(),
		"hourly_stats":  s.HourlyStats,
	}
}
