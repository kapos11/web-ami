package actions

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// Endpoint Web AMI
var BaseURL = "http://127.0.0.1:8088/asterisk/manager"

func SendAction(data url.Values) {
	resp, err := http.Post(BaseURL, "application/x-www-form-urlencoded", strings.NewReader(data.Encode()))
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Println("Response :>>>>")
	fmt.Println(string(body))
}
