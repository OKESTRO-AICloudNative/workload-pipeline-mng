package lib

import (
	"log"
	"strconv"
	"strings"

	db "workload-pipeline-mng/components/core/common/utils-api/mysql"

	tgbot "workload-pipeline-mng/components/core/common/utils-api/telegram"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func check(e error) {
	if e != nil {
		log.Println(e.Error())
	}
}

func TelegramBotCommander() {

	USER_NAME := "사용자"

	TG_BOT, TG_ERROR := tgbotapi.NewBotAPI(tgbot.GetBotToken())
	if TG_ERROR != nil {
		check(TG_ERROR)
	}

	TG_BOT.Debug = false

	log.Printf("Authorized on account %s", TG_BOT.Self.UserName)

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	TG_BOT_UPDATES := TG_BOT.GetUpdatesChan(u)

	for update := range TG_BOT_UPDATES {
		if update.Message != nil { // If we got a message
			log.Printf("[%s] %s %d\n", update.Message.From.UserName, update.Message.Text, update.Message.Chat.ID)

			if update.Message.IsCommand() {
				msg := tgbotapi.NewMessage(update.Message.Chat.ID, "")
				switch update.Message.Command() {
				case "check":
					msg.Text = "I'm OK."
				case "help":
					msg.Text = "workload-pipeline-mng Bot 명령 안내\n\n"
					msg.Text = msg.Text + "/credits {project} : 입력 프로젝트 단위 잔여 크레딧 확인\n"
					msg.Text = msg.Text + "/info {t_no} : 입력 t_no에 대한 상태 정보 확인\n"
					msg.Text = msg.Text + "/status {project} : 입력 프로젝트 단위 최종 상태 정보 확인\n"
					msg.Text = msg.Text + "/server " + USER_NAME + " 단위 최종 사용 서버 정보 확인\n"

				case "credits":
					msg.Text = "프로젝트 단위 잔여 크레딧 안내.\n\n"

					tmpStr := strings.Replace(update.Message.Text, "/credits ", "", -1)
					tmpProject := strings.Split(tmpStr, " ")

					tmpMsg := db.GetRemainCreditsByProject(tmpProject[0])
					msg.Text = msg.Text + tmpMsg

				case "info":
					msg.Text = "t_no에 대한 상태 정보.\n\n"

					tmpStr := strings.Replace(update.Message.Text, "/info ", "", -1)
					tmpTno := strings.Split(tmpStr, " ")

					_, err := strconv.Atoi(tmpTno[0])
					if err != nil {
						msg.Text = "입력 값이 올바르지 않습니다."
					} else {
						msg.Text = msg.Text + db.GetInfoByTno(tmpTno[0])
					}

				case "status":
					msg.Text = "프로젝트 단위 사용자 최종 상태 정보.\n\n"

					tmpStr := strings.Replace(update.Message.Text, "/status ", "", -1)
					tmpProject := strings.Split(tmpStr, " ")

					tmpInfo := db.GetFinalStatusAllUsers(tmpProject[0])

					msg.Text = msg.Text + tmpInfo

				case "server":
					msg.Text = USER_NAME + " 단위 최종 사용 서버 정보.\n\n"

					tmpMsg := db.GetUsedServerInfo()
					msg.Text = msg.Text + tmpMsg

				default:
					msg.Text = "I don't know that command. Please check the available command via /help"
				}
				TG_BOT.Send(msg)
			}
		}
	}
}
