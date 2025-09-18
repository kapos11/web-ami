package main

import (
	"net/url"
	"web-ami/actions"
)

func main() {
	//login to Web AMI
	login := url.Values{}
	login.Set("action", "login")
	login.Set("username", "abdalla")
	login.Set("secret", "1234")
	actions.SendAction(login)

	//ping Web AMI
	ping := url.Values{}
	ping.Set("action", "ping")
	actions.SendAction(ping)

}
