package internals

import (
	"context"
	"fmt"
	"os"
	"strings"

	tu "github.com/mymmrac/telego/telegoutil"

	"github.com/mymmrac/telego"
)

type Telegram struct {
	Token string
	Bot   *telego.Bot
	Ctx   context.Context
}

func NewTelegram(token string) (*Telegram, error) {
	bot, err := telego.NewBot(token, telego.WithDefaultDebugLogger())
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	return &Telegram{
		Token: token,
		Bot:   bot,
		Ctx:   context.Background(),
	}, nil
}

func (s *Telegram) Printme() {
	botUser, err := s.Bot.GetMe(context.Background())
	if err != nil {
		fmt.Println("Error:", err)
	}
	fmt.Printf("Bot user: %+v\n", botUser)
}
func (s *Telegram) Run() {
	updates, _ := s.Bot.UpdatesViaLongPolling(s.Ctx, nil)
	for update := range updates {
		if update.Message != nil {

			chatID := update.Message.Chat.ID
			if strings.Contains(update.Message.Text, "url:") {
				link := strings.Split(update.Message.Text, "url:")[1]
				s.Bot.SendMessage(s.Ctx, tu.Message(tu.ID(chatID), link))
			}

		}
	}
}

