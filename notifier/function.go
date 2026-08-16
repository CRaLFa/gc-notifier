package notifier

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/GoogleCloudPlatform/functions-framework-go/functions"
	"github.com/google/uuid"
	"github.com/line/line-bot-sdk-go/v8/linebot/messaging_api"
	"github.com/samber/lo"
)

type parameters struct {
	GarbageType   string `json:"garbageType"`
	IsPreviousDay bool   `json:"isPreviousDay"`
	// 隔週収集の基準日 (YYYY-MM-DD)。
	// 指定した場合、基準日から 14 日周期に当たる日以外は通知しない。
	BiweeklyBase string `json:"biweeklyBase"`
}

var jst = time.FixedZone("Asia/Tokyo", 9*60*60)

func init() {
	functions.HTTP("PostNotification", handler)
}

func handler(w http.ResponseWriter, r *http.Request) {
	defer func() {
		_ = r.Body.Close()
	}()

	body, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to read request body: %v\n", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var params parameters
	if err := json.Unmarshal(body, &params); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to parse request body: %v\n", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	d := lo.Ternary(params.IsPreviousDay, "明日", "今日")
	t := time.Now().In(jst)
	if params.IsPreviousDay {
		t = t.AddDate(0, 0, 1)
	}

	if params.BiweeklyBase != "" {
		base, err := time.ParseInLocation(time.DateOnly, params.BiweeklyBase, jst)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to parse biweeklyBase: %v\n", err)
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if !isOnBiweeklyCycle(base, t) {
			return
		}
	}

	bot, err := messaging_api.NewMessagingApiAPI(os.Getenv("LINE_CHANNEL_ACCESS_TOKEN"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create LINE bot client: %v\n", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	req := &messaging_api.PushMessageRequest{
		To: os.Getenv("LINE_GROUP_ID"),
		Messages: []messaging_api.MessageInterface{
			&messaging_api.TextMessage{
				Text: fmt.Sprintf("%s (%s) は %s の収集日です", d, weekdayToJa(t.Format("1/2・Mon")), params.GarbageType),
			},
		},
	}
	_, err = bot.PushMessage(req, uuid.NewString())
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to send message: %v\n", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// t が base から 14 日周期に当たる日かどうかを返す。
// 判定は JST の日付単位で行う。
func isOnBiweeklyCycle(base, t time.Time) bool {
	truncate := func(x time.Time) time.Time {
		x = x.In(jst)
		return time.Date(x.Year(), x.Month(), x.Day(), 0, 0, 0, 0, jst)
	}
	days := int(truncate(t).Sub(truncate(base)).Hours() / 24)
	return (days%14+14)%14 == 0
}

func weekdayToJa(s string) string {
	return strings.NewReplacer(
		"Sun", "日",
		"Mon", "月",
		"Tue", "火",
		"Wed", "水",
		"Thu", "木",
		"Fri", "金",
		"Sat", "土",
	).Replace(s)
}
