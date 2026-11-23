// sample code for telegram-bot-go (receive webhooks),
//
// last update: 2026.09.12.

package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	bot "github.com/meinside/telegram-bot-go"
)

const (
	webhookHost  = "my.host.com"
	webhookPort  = 8443
	certFilepath = "./cert.pem"
	keyFilepath  = "./cert.key"

	requestTimeoutSeconds = 10
	typingDelaySeconds    = 1
)

// function for handling webhook updates
func webhookHandler(b *bot.Bot, webhook bot.Update, err error) {
	if err == nil {
		if webhook.HasMessage() {
			ctx, cancel := context.WithTimeout(context.TODO(), requestTimeoutSeconds*time.Second)
			defer cancel()

			// 'is typing...'
			_, _ = b.SendChatAction(
				ctx,
				webhook.Message.Chat.ID,
				bot.ChatActionTyping,
				nil,
			)
			time.Sleep(typingDelaySeconds * time.Second)

			var message string

			if webhook.Message.HasContact() {
				message = fmt.Sprintf(
					"I received @%s's phone no.: %s",
					*webhook.Message.From.Username,
					webhook.Message.Contact.PhoneNumber,
				)
			} else if webhook.Message.HasLocation() {
				message = fmt.Sprintf(
					"I received @%s's location: (%f, %f)",
					*webhook.Message.From.Username,
					webhook.Message.Location.Latitude,
					webhook.Message.Location.Longitude,
				)
			} else {
				if webhook.Message.HasText() {
					message = fmt.Sprintf(
						"I received @%s's message: %s",
						*webhook.Message.From.Username,
						*webhook.Message.Text,
					)
				} else {
					message = fmt.Sprintf(
						"I received @%s's message",
						*webhook.Message.From.Username,
					)
				}
			}

			ctx2, cancel2 := context.WithTimeout(context.TODO(), requestTimeoutSeconds*time.Second)
			defer cancel2()

			// send message
			if sent, _ := b.SendMessage(
				ctx2,
				webhook.Message.Chat.ID,
				message,
				bot.OptionsSendMessage{}.
					SetReplyParameters(bot.NewReplyParameters(webhook.Message.MessageID)). // show original message
					SetReplyMarkup(bot.NewReplyKeyboardMarkup(                             // show keyboards
						[][]bot.KeyboardButton{
							{
								bot.NewKeyboardButton("Just a button"),
							},
							{
								bot.NewKeyboardButton("Request contact").
									SetRequestContact(true),
								bot.NewKeyboardButton("Request location").
									SetRequestLocation(true),
							},
						},
					)),
			); !sent.OK {
				log.Printf(
					"*** failed to send message: %s",
					*sent.Description,
				)
			}
		} else if webhook.HasInlineQuery() {
			// articles for inline query
			article1, _ := bot.NewInlineQueryResultArticle(
				"Star Wars quotes",
				"I am your father.",
				"Darth Vader")
			article2, _ := bot.NewInlineQueryResultArticle(
				"Star Wars quotes",
				"I know.",
				"Han Solo")

			results := []any{
				article1,
				article2,
			}

			ctx, cancel := context.WithTimeout(context.TODO(), requestTimeoutSeconds*time.Second)
			defer cancel()

			// answer inline query
			if sent, _ := b.AnswerInlineQuery(
				ctx,
				webhook.InlineQuery.ID,
				results,
				nil,
			); !sent.OK {
				log.Printf(
					"*** failed to answer inline query: %s",
					*sent.Description,
				)
			}
		}
	} else {
		log.Printf(
			"*** error while receiving webhook (%s)",
			err.Error(),
		)
	}
}

// generate bot's name
func botName(bot *bot.BotFullInfo) string {
	if bot != nil {
		if bot.Username != nil {
			return fmt.Sprintf("@%s (%s)", *bot.Username, bot.FirstName)
		} else {
			return bot.FirstName
		}
	}

	return "Unknown"
}

func main() {
	if apiToken, exists := os.LookupEnv("TELEGRAM_BOT_API_TOKEN"); exists {
		verbose := false
		if v, exists := os.LookupEnv("VERBOSE"); exists {
			verbose = v == "true"
		}

		client := bot.NewClient(apiToken)
		client.Verbose = verbose

		ctx, cancel := context.WithTimeout(context.TODO(), requestTimeoutSeconds*time.Second)
		defer cancel()

		// get info about this bot
		if me, _ := client.GetMe(ctx); me.OK {
			log.Printf("Bot information: %s", botName(me.Result))

			ctx, cancel := context.WithTimeout(context.TODO(), requestTimeoutSeconds*time.Second)
			defer cancel()

			// delete webhook
			if unhooked, _ := client.DeleteWebhook(ctx, true); unhooked.OK {
				// generate certificate and private key for testing
				if err := bot.GenCertAndKey(
					webhookHost,
					certFilepath,
					keyFilepath,
					10*365,
				); err == nil {
					ctx, cancel := context.WithTimeout(context.TODO(), requestTimeoutSeconds*time.Second)
					defer cancel()

					// set webhook
					if hooked, _ := client.SetWebhook(
						ctx,
						webhookHost,
						webhookPort,
						bot.OptionsSetWebhook{}.
							SetCertificate(certFilepath),
					); hooked.OK {
						// on success, start webhook server
						client.StartWebhookServerAndWait(
							certFilepath,
							keyFilepath,
							webhookHandler,
						)
					} else {
						panic("failed to set webhook")
					}
				} else {
					panic("failed to generate cert/key: " + err.Error())
				}
			} else {
				panic("failed to delete webhook")
			}
		} else {
			panic("failed to get info of the bot")
		}
	} else {
		panic("environment variable 'TELEGRAM_BOT_API_TOKEN' is not set")
	}
}
