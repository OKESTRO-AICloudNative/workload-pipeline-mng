package telegram

import (
	"log"
	"os"
	"strconv"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	status "workload-pipeline-mng/components/core/common/status"
	db "workload-pipeline-mng/components/core/common/utils-api/mysql"
)

// Telegram bot Info.
var (
	BOT_NAME  = os.Getenv("BOT_NAME")
	BOT_TOKEN = os.Getenv("BOT_TOKEN")
	CHAT_ID_  = os.Getenv("CHAT_ID")
	CHAT_ID   int64

	MSG_LIMIT = 3800 // Each message max byte is 4000
)

var (
	TG_BOT   *tgbotapi.BotAPI = nil
	TG_ERROR error            = nil

	TG_BOT_UPDATES tgbotapi.UpdatesChannel = nil
)

func init() {
	os.Setenv("TZ", "Asia/Seoul")

	CHAT_ID, _ = strconv.ParseInt(CHAT_ID_, 10, 64)
}

func check(e error) {
	if e != nil {
		log.Println(e.Error())
	}
}

func GetBotToken() string {
	return BOT_TOKEN
}

func GetTimeAndFormat(types string) string {

	var ret string

	now := time.Now()

	switch types {
	case "second":
		ret = now.Format("2006-01-02 15:04:05")
	case "millisecond":
		ret = now.Format("2006-01-02 15:04:05.999")

	default:
		ret = now.Format("2006-01-02 15:04:05")
	}

	return ret
}

func GetInstance() *tgbotapi.BotAPI {

	if TG_BOT == nil {
		TG_BOT, TG_ERROR := tgbotapi.NewBotAPI(BOT_TOKEN)
		if TG_ERROR != nil {
			check(TG_ERROR)
		}

		TG_BOT.Debug = false

		log.Printf("Authorized on account %s", TG_BOT.Self.UserName)

		u := tgbotapi.NewUpdate(0)
		u.Timeout = 60

		TG_BOT_UPDATES = TG_BOT.GetUpdatesChan(u)
	}

	if TG_BOT == nil {
		log.Println("**********")
	}

	return TG_BOT
}

func SEND_TELEGRAM_MSG(arg string) {

	TG_BOT, TG_ERROR := tgbotapi.NewBotAPI(BOT_TOKEN)
	if TG_ERROR != nil {
		check(TG_ERROR)
	}

	TG_BOT.Debug = false

	dmsg := tgbotapi.NewMessage(CHAT_ID, arg)

	TG_BOT.Send(dmsg)
}

func SendMessageWithType(argTeamId, argMessage, argType string) {

	TG_BOT, TG_ERROR := tgbotapi.NewBotAPI(BOT_TOKEN)
	if TG_ERROR != nil {
		check(TG_ERROR)
	}

	TG_BOT.Debug = false

	var preMsg string
	preMsg = string(GetTimeAndFormat("second")) + "\n\n"

	switch argType {
	case TYPE_INFO:
		preMsg = preMsg + "ℹ️ - "
	case TYPE_QUESTION:
		preMsg = preMsg + "❓ - "
	default:
	}

	tmpTeamName := db.GetNameByID(argTeamId)
	preMsg = preMsg + "[" + tmpTeamName + "(" + argTeamId + ")]\n"

	msg := preMsg + argMessage
	dmsg := tgbotapi.NewMessage(CHAT_ID, msg)

	TG_BOT.Send(dmsg)
}

func SendMessageWithStatus(argTeamId string, argMessage string, argIsError bool) {

	TG_BOT, TG_ERROR := tgbotapi.NewBotAPI(BOT_TOKEN)
	if TG_ERROR != nil {
		check(TG_ERROR)
	}

	TG_BOT.Debug = false

	// get MaxTno by TeamId and final status
	t_no := strconv.Itoa(db.GetMaxTNO(argTeamId))
	finalStatus := db.GetFinalStatus(argTeamId)

	var preMsg string

	if argIsError {
		if finalStatus == status.EXECUTION_TIMEOUT {
			preMsg = string(GetTimeAndFormat("second")) + "\n\n" + "⏰ - "
		} else {
			preMsg = string(GetTimeAndFormat("second")) + "\n\n" + "❌ - "
		}
	} else {
		if finalStatus == status.ALL_COMPLETE {
			preMsg = string(GetTimeAndFormat("second")) + "\n\n" + "✅ - "
		} else {
			preMsg = string(GetTimeAndFormat("second")) + "\n\n" + "ℹ️ - "
		}
	}

	tmpTeamName := db.GetNameByID(argTeamId)
	preMsg = preMsg + "[" + t_no + "] [" + tmpTeamName + "(" + argTeamId + ")]\n"

	msg := preMsg + argMessage
	dmsg := tgbotapi.NewMessage(CHAT_ID, msg)

	TG_BOT.Send(dmsg)
}

func SendMessageWithLogs(argTeamId, argMessage string, argLogs []byte, argIsError bool) {

	TG_BOT, TG_ERROR := tgbotapi.NewBotAPI(BOT_TOKEN)
	if TG_ERROR != nil {
		check(TG_ERROR)
	}

	TG_BOT.Debug = false

	// get MaxTno by TeamId
	t_no := strconv.Itoa(db.GetMaxTNO(argTeamId))

	var preMsg string

	if argIsError {
		preMsg = string(GetTimeAndFormat("second")) + "\n\n" + "❌ - "
	} else {
		preMsg = string(GetTimeAndFormat("second")) + "\n\n" + "ℹ️ - "
	}

	tmpTeamName := db.GetNameByID(argTeamId)
	preMsg = preMsg + "[" + t_no + "] [" + tmpTeamName + "(" + argTeamId + ")]\n"

	if len(string(argLogs)) > MSG_LIMIT {
		argMessage = argMessage + "\n\n" + string(argLogs)[MSG_LIMIT:]
	} else {
		argMessage = argMessage + "\n\n" + string(argLogs)
	}

	msg := preMsg + argMessage
	dmsg := tgbotapi.NewMessage(CHAT_ID, msg)

	TG_BOT.Send(dmsg)

}
