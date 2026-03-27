package telegram

import (
	"context"
	"fmt"
	"io"
	"math/rand"

	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/telegram/downloader"
	"github.com/gotd/td/telegram/updates"
	"github.com/gotd/td/tg"
)

type AuthCallbacks struct {
	GetPhone    func() string
	GetCode     func() string
	GetPassword func() string
}

type webAuth struct {
	cb AuthCallbacks
}

func (a webAuth) Phone(_ context.Context) (string, error) {
	if a.cb.GetPhone == nil {
		return "", fmt.Errorf("phone callback missing")
	}
	return a.cb.GetPhone(), nil
}

func (a webAuth) Password(_ context.Context) (string, error) {
	if a.cb.GetPassword == nil {
		return "", fmt.Errorf("password callback missing")
	}
	return a.cb.GetPassword(), nil
}

func (a webAuth) Code(_ context.Context, _ *tg.AuthSentCode) (string, error) {
	if a.cb.GetCode == nil {
		return "", fmt.Errorf("code callback missing")
	}
	return a.cb.GetCode(), nil
}

func (a webAuth) AcceptTermsOfService(_ context.Context, tos tg.HelpTermsOfService) error {
	fmt.Printf("Telegram Terms: %s\n", tos.Text)
	return nil
}

func (a webAuth) SignUp(_ context.Context) (auth.UserInfo, error) {
	return auth.UserInfo{}, fmt.Errorf("signup not supported via bridge")
}

type Client struct {
	AppID      int
	AppHash    string
	Client     *telegram.Client
	Dispatcher *updates.Manager
	Downloader *downloader.Downloader
	AuthCB         AuthCallbacks
	MessageHandler func(*tg.Message)
	ReadyHandler   func(context.Context, *telegram.Client) error
}

func NewClient(appID int, appHash string, cb AuthCallbacks) *Client {
	return &Client{
		AppID:   appID,
		AppHash: appHash,
		AuthCB:  cb,
	}
}

// Update dispatcher...

// Custom Updates Hanlder Wrapper
type simpleHandler func(context.Context, tg.UpdatesClass) error

func (s simpleHandler) Handle(ctx context.Context, u tg.UpdatesClass) error {
	return s(ctx, u)
}

// Start connects to Telegram, authenticates, and listens for updates
func (c *Client) Start(ctx context.Context) error {
	// Custom Update Dispatcher
	d := updates.New(updates.Config{
		Handler: simpleHandler(func(ctx context.Context, u tg.UpdatesClass) error {
			if c.MessageHandler == nil { return nil }
			// Helper to process a single update
			processUpdate := func(upd tg.UpdateClass) {
				switch v := upd.(type) {
				case *tg.UpdateNewChannelMessage:
					if m, ok := v.Message.(*tg.Message); ok {
						c.MessageHandler(m)
					}
				case *tg.UpdateNewMessage:
					if m, ok := v.Message.(*tg.Message); ok {
						c.MessageHandler(m)
					}
				}
			}

			// Handle different Top-Level Update Types
			switch v := u.(type) {
			case *tg.UpdateShortMessage:
				msg := &tg.Message{
					ID:      v.ID,
					Message: v.Message,
					PeerID:  &tg.PeerUser{UserID: v.UserID},
				}
				c.MessageHandler(msg)
			case *tg.UpdateShortChatMessage:
				msg := &tg.Message{
					ID:      v.ID,
					Message: v.Message,
					PeerID:  &tg.PeerChat{ChatID: v.ChatID},
				}
				c.MessageHandler(msg)
			case *tg.Updates:
				for _, upd := range v.Updates {
					processUpdate(upd)
				}
			case *tg.UpdatesCombined:
				for _, upd := range v.Updates {
					processUpdate(upd)
				}
			}
			return nil
		}),
	})

	// Initialize Client with Session Storage
	c.Client = telegram.NewClient(c.AppID, c.AppHash, telegram.Options{
		UpdateHandler: d,
		SessionStorage: &telegram.FileSessionStorage{
			Path: "telegram.session",
		},
	})

	c.Dispatcher = d
	c.Downloader = downloader.NewDownloader()

	return c.Client.Run(ctx, func(ctx context.Context) error {
		// Authentication Flow
		flow := auth.NewFlow(webAuth{cb: c.AuthCB}, auth.SendCodeOptions{})
		if err := c.Client.Auth().IfNecessary(ctx, flow); err != nil {
			return err
		}

		// Fetch user info
		user, err := c.Client.Self(ctx)
		if err != nil {
			return err
		}
		fmt.Printf("Telegram: Logged in as %s (%s)\n", user.FirstName, user.Username)

		fmt.Println("Telegram: Listening for updates...")

		fmt.Println("Telegram: Listening for updates...")

		if c.ReadyHandler != nil {
			if err := c.ReadyHandler(ctx, c.Client); err != nil {
				return err
			}
		}

		// Block until context cancelled
		<-ctx.Done()
		return nil
	})
}

func (c *Client) Stop() {
	// Stop is implicitly handled by context cancellation in Run
}

func (c *Client) Download(ctx context.Context, loc tg.InputFileLocationClass, w io.Writer) error {
	_, err := c.Downloader.Download(c.Client.API(), loc).Stream(ctx, w)
	return err
}

func (c *Client) SendMessage(ctx context.Context, userID int64, text string) error {
	_, err := c.Client.API().MessagesSendMessage(ctx, &tg.MessagesSendMessageRequest{
		Peer:     &tg.InputPeerUser{UserID: userID},
		Message:  text,
		RandomID: rand.Int63(),
	})
	return err
}

type Dialog struct {
	ID    int64
	Title string
	Type  string // "channel", "chat", "user"
}

func (c *Client) GetDialogs(ctx context.Context) ([]Dialog, error) {
	if c.Client == nil {
		return nil, fmt.Errorf("telegram client not started")
	}

	raw, err := c.Client.API().MessagesGetDialogs(ctx, &tg.MessagesGetDialogsRequest{
		Limit:      100,
		OffsetPeer: &tg.InputPeerEmpty{},
	})
	if err != nil {
		return nil, err
	}

	var results []Dialog
	switch v := raw.(type) {
	case *tg.MessagesDialogsSlice:
		for _, chat := range v.Chats {
			d := Dialog{}
			switch cc := chat.(type) {
			case *tg.Channel:
				d.ID = cc.ID
				d.Title = cc.Title
				d.Type = "channel"
			case *tg.Chat:
				d.ID = cc.ID
				d.Title = cc.Title
				d.Type = "chat"
			}
			if d.ID != 0 {
				results = append(results, d)
			}
		}
	case *tg.MessagesDialogs:
		for _, chat := range v.Chats {
			d := Dialog{}
			switch cc := chat.(type) {
			case *tg.Channel:
				d.ID = cc.ID
				d.Title = cc.Title
				d.Type = "channel"
			case *tg.Chat:
				d.ID = cc.ID
				d.Title = cc.Title
				d.Type = "chat"
			}
			if d.ID != 0 {
				results = append(results, d)
			}
		}
	}

	return results, nil
}
