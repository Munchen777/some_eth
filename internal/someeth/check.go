package someeth

import (
	"encoding/json"
	"fmt"
	"time"

	log "github.com/sirupsen/logrus"
	"github.com/tidwall/gjson"
	"github.com/valyala/fasthttp"

	accTypes "main/pkg/types"
	"main/pkg/global"
	"main/pkg/utils"
)

func checkMakeRequest(accountData *accTypes.AccountData) (bool, error) {
	var result bool
	var err error
	url := "https://something.meme/api/query/airdrop"

	for i := 1; i < 6; i++ {
		payload := map[string]interface{}{
			"address": accountData.AccountLogData,
			"payload": "LWJQTG91bnR0ehMReDEwY2NwUBVjODU4NSZQA30=",
		}
		payloadBytes, _ := json.Marshal(payload)

		client := utils.GetClient()

		req := fasthttp.AcquireRequest()
		req.SetRequestURI(url)
		req.Header.SetMethod("POST")
		req.Header.Set("accept", "*/*")
		req.Header.Set("accept-language", "ru-RU,ru;q=0.6")
		req.Header.Set("cache-control", "no-cache")
		req.Header.SetContentType("application/json")
		req.Header.Set("origin", "https://something.meme")
		req.Header.Set("pragma", "no-cache")
		req.Header.Set("priority", "u=1, i")
		req.Header.SetReferer("https://something.meme/airdrop")
		req.Header.Set("sec-ch-ua", `"Not(A:Brand";v="99", "Brave";v="133", "Chromium";v="133"`)
		req.Header.Set("sec-ch-ua-mobile", "?0")
		req.Header.Set("sec-ch-ua-platform", `"macOS"`)
		req.Header.Set("sec-fetch-dest", "empty")
		req.Header.Set("sec-fetch-mode", "cors")
		req.Header.Set("sec-fetch-site", "same-origin")
		req.Header.Set("sec-gpc", "1")
		req.Header.SetUserAgent("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/133.0.0.0 Safari/537.36")
		req.SetBody(payloadBytes)

		resp := fasthttp.AcquireResponse()
		defer fasthttp.ReleaseRequest(req)
		defer fasthttp.ReleaseResponse(resp)

		if err = client.Do(req, resp); err != nil {
			msg := fmt.Sprintf("[%d/%d] | %s | Retry %d | [CheckMakeRequest] | Failed to do request: %v\n",
				global.CurrentProgress, global.TargetProgress, accountData.AccountAddress, i, err,
			)
			log.Warn(msg)
			continue
		}

		respStatus := resp.StatusCode()
		respBody := resp.Body()
		json := string(respBody)

		if respStatus != fasthttp.StatusOK {
			msg := fmt.Sprintf("[%d/%d] | %s | Retry %d | [CheckMakeRequest] | Wrong Response Status Code: %v\n",
				global.CurrentProgress, global.TargetProgress, accountData.AccountAddress, i, respStatus,
			)
			log.Warn(msg)
			continue
		}

		amount := gjson.Get(json, "data.amount").String()
		respErr := gjson.Get(json, "data.error").Bool()

		if respErr {
			msg := fmt.Sprintf("[%d/%d] | %s | Retry %d | [CheckMakeRequest] | Error in response data. Error: %t. Sleep 3 sec ...\n",
				global.CurrentProgress, global.TargetProgress, accountData.AccountAddress, i, respErr,
			)
			log.Error(msg)
			time.Sleep(3 * time.Second)
			continue

		} else if !respErr {
			msg := fmt.Sprintf("[%d/%d] | %s | Retry %d | [CheckMakeRequest] | Amount: %s\n",
				global.CurrentProgress, global.TargetProgress, accountData.AccountAddress, i, amount,
			)
			result = true
			log.Info(msg)
			break
		}
	}
	return result, err
}

func Check(accountData accTypes.AccountData) (bool, error) {
	log.Infof("[%d/%d] | %s | [Check] | Start Checking $SOMEETH ...\n",
		global.CurrentProgress, global.TargetProgress, accountData.AccountAddress,
	)

	result, err := checkMakeRequest(&accountData)
	if result && err == nil {
		msg := fmt.Sprintf("[%d/%d] | %s | [Check] | Successfully checked $SOMEETH points amount\n",
			global.CurrentProgress, global.TargetProgress, accountData.AccountAddress,
		)
		log.Info(msg)
	} else {
		msg := fmt.Sprintf("[%d/%d] | %s | [Check] | Failed during checking $SOMEETH points amount\n",
			global.CurrentProgress, global.TargetProgress, accountData.AccountAddress,
		)
		log.Error(msg)
	}

	return result, err
}
