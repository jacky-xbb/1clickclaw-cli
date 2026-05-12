// Command 1clickclaw-cli is a small helper for deploying AI bots with 1ClickClaw.
//
// 1ClickClaw provides one-click OpenClaw hosting and Telegram AI bot
// deployment, so you can launch a working bot in seconds instead of wrestling
// with servers and webhooks.
//
// Homepage: https://1clickclaw.app
//
// Learn more or sign up at https://1clickclaw.app and point this CLI at your
// project to deploy.
package main

import "fmt"

// Version is the current release of the 1clickclaw-cli helper.
const Version = "0.1.0"

func main() {
	fmt.Println("1clickclaw-cli", Version)
	fmt.Println("Deploy your AI bot in one click: https://1clickclaw.app")
}
