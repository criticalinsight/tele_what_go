package safety

import (
	"encoding/json"
	"os"
	"time"
)

type safetyState struct {
	LastStatusTime time.Time `json:"last_status_time"`
	StatusToday    int32     `json:"status_today"`
	LastDayReset   time.Time `json:"last_day_reset"`
	DMTokens       int32     `json:"dm_tokens"`
	LastDM         time.Time `json:"last_dm"`
	MediaBytesHour int64     `json:"media_bytes_hour"`
	LastHourReset  time.Time `json:"last_hour_reset"`
	ErrorCount     int32     `json:"error_count"`
	CoolDownUntil  time.Time `json:"cool_down_until"`
	HourlyStats    [24]int   `json:"hourly_stats"`
}

var stateFile = "safety.json"

// Save persists the current state to disk
func (s *SafetyManager) Save() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	state := safetyState{
		LastStatusTime: s.lastStatusTime,
		StatusToday:    s.statusToday,
		LastDayReset:   s.lastDayReset,
		DMTokens:       s.dmTokens,
		LastDM:         s.lastDM,
		MediaBytesHour: s.mediaBytesHour,
		LastHourReset:  s.lastHourReset,
		ErrorCount:     s.errorCount,
		CoolDownUntil:  s.coolDownUntil,
		HourlyStats:    s.HourlyStats,
	}

	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(stateFile, data, 0644)
}

// Load restores state from disk
func (s *SafetyManager) Load() error {
	data, err := os.ReadFile(stateFile)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	var state safetyState
	if err := json.Unmarshal(data, &state); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.lastStatusTime = state.LastStatusTime
	s.statusToday = state.StatusToday
	s.lastDayReset = state.LastDayReset
	s.dmTokens = state.DMTokens
	s.lastDM = state.LastDM
	s.mediaBytesHour = state.MediaBytesHour
	s.lastHourReset = state.LastHourReset
	s.errorCount = state.ErrorCount
	s.coolDownUntil = state.CoolDownUntil
	s.HourlyStats = state.HourlyStats

	return nil
}
