package whatsapp

import (
	"context"
	"fmt"
	"time"

	"go.mau.fi/whatsmeow"

	"go.mau.fi/whatsmeow/store/sqlstore"
	waLog "go.mau.fi/whatsmeow/util/log"
	_ "modernc.org/sqlite"
)

type Client struct {
	WA         *whatsmeow.Client
	Container  *sqlstore.Container
	QRCallback    func(code string)
	LoginCallback func()
}

func NewClient(dbFile string, qrCallback func(code string)) (*Client, error) {
	dbLog := waLog.Stdout("Database", "DEBUG", true)
	clientLog := waLog.Stdout("Client", "DEBUG", true)

	container, err := sqlstore.New(context.Background(), "sqlite", "file:"+dbFile+"?_pragma=foreign_keys(1)&_busy_timeout=5000&_journal_mode=WAL", dbLog)
	if err != nil {
		return nil, fmt.Errorf("failed to init db: %w", err)
	}

	deviceStore, err := container.GetFirstDevice(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to get device: %w", err)
	}

	client := whatsmeow.NewClient(deviceStore, clientLog)
	return &Client{WA: client, Container: container, QRCallback: qrCallback}, nil
}

func (c *Client) Start(ctx context.Context) error {
	return c.Connect()
}

func (c *Client) Stop() {
	c.Disconnect()
}

func (c *Client) Connect() error {
	if c.WA.Store.ID == nil {
		fmt.Println("No WhatsApp session found. Starting QR sequence...")
		qrChan, err := c.WA.GetQRChannel(context.Background())
		if err != nil {
			return fmt.Errorf("failed to get QR channel: %w", err)
		}

		// Handle QR codes in background to broadcast to UI
		go func() {
			fmt.Println("QR Listener started.")
			for evt := range qrChan {
				switch evt.Event {
				case "code":
					fmt.Printf("Received new QR code: %s...\n", evt.Code[:10])
					if c.QRCallback != nil {
						c.QRCallback(evt.Code)
					}
				case "timeout":
					fmt.Println("WA QR Channel timed out.")
					return
				case "success":
					fmt.Println("QR Scan Successful!")
					if c.LoginCallback != nil {
						c.LoginCallback()
					}
					return
				default:
					fmt.Printf("WA Login Event: %s\n", evt.Event)
				}
			}
		}()

		fmt.Println("Connecting WhatsApp to generate QR...")
		err = c.WA.Connect()
		if err != nil {
			return fmt.Errorf("failed to connect WA: %w", err)
		}
	} else {
		fmt.Println("Session found in database. Connecting WhatsApp...")
		err := c.WA.Connect()
		if err != nil {
			fmt.Printf("Failed to connect with session: %v.\n", err)
			return err
		}
		fmt.Println("WhatsApp Connected via Session.")
		if c.LoginCallback != nil {
			c.LoginCallback()
		}
	}
	return nil
}

func (c *Client) PairPhone(phone string) (string, error) {
	// 1. Sanitize phone number (digits only)
	cleanPhone := ""
	for _, r := range phone {
		if r >= '0' && r <= '9' {
			cleanPhone += string(r)
		}
	}

	if cleanPhone == "" {
		return "", fmt.Errorf("phone number must contain only digits (e.g., 254769000111)")
	}

	fmt.Printf("Attempting Phone Pairing for: %s\n", cleanPhone)

	if !c.WA.IsConnected() {
		return "", fmt.Errorf("client not connected to WhatsApp servers")
	}

	// whatsmeow recommends calling this when connected.
	// We add a small delay to ensure the connection is settled.
	time.Sleep(2 * time.Second)

	code, err := c.WA.PairPhone(context.Background(), cleanPhone, true, whatsmeow.PairClientChrome, "Chrome (Windows)")
	if err != nil {
		return "", fmt.Errorf("pairing failed: %w", err)
	}
	return code, nil
}

func (c *Client) Disconnect() {
	c.WA.Disconnect()
}

func (c *Client) AddEventHandler(handler func(interface{})) {
	c.WA.AddEventHandler(handler)
}

type Chat struct {
	JID  string
	Name string
}

func (c *Client) GetChats() ([]Chat, error) {
	if c.WA == nil {
		return nil, fmt.Errorf("whatsapp client not initialized")
	}

	chats, err := c.WA.Store.Contacts.GetAllContacts(context.Background())
	if err != nil {
		return nil, err
	}

	var results []Chat
	for jid, contact := range chats {
		name := contact.FullName
		if name == "" {
			name = contact.PushName
		}
		if name == "" {
			name = jid.String()
		}
		results = append(results, Chat{
			JID:  jid.String(),
			Name: name,
		})
	}

	// Also fetch groups from store
	groups, err := c.WA.GetJoinedGroups(context.Background())
	if err != nil {
		return nil, err
	}
	for _, g := range groups {
		results = append(results, Chat{
			JID:  g.JID.String(),
			Name: g.Name,
		})
	}

	return results, nil
}
