package main

import (
	"EasierConnect/core"
	"flag"
	"fmt"
	"log"
	"net/url"
	"runtime"
	"time"

	"github.com/pquerna/otp/totp"
)

func main() {
	// CLI args
	vpnUrlRaw, username, password, socksBind, twfId, totpKey := "", "", "", "", "", ""
	flag.StringVar(&vpnUrlRaw, "vpn-url", "", "EasyConnect VPN server URL (https://vpn.nju.edu.cn)")
	flag.StringVar(&username, "username", "", "Your username")
	flag.StringVar(&password, "password", "", "Your password")
	flag.StringVar(&totpKey, "totp-key", "", "If provided, this program will automatically generate TOTP code using this key and and input it, instead of asking user.")
	flag.StringVar(&socksBind, "socks-bind", ":1080", "The addr socks5 server listens on (e.g. 0.0.0.0:1080)")
	flag.StringVar(&twfId, "twf-id", "", "Login using twfID captured (mostly for debug usage)")
	debugDump := false
	flag.BoolVar(&debugDump, "debug-dump", false, "Enable traffic debug dump (only for debug usage)")
	flag.Parse()

	if vpnUrlRaw == "" || ((username == "" || password == "") && twfId == "") {
		log.Fatal("Missing required cli args, refer to `njuconnect --help`.")
	}

	vpnUrl, err := url.Parse(vpnUrlRaw)
	if err != nil {
		log.Fatal("Invalid vpn-url: ", vpnUrlRaw)
	}
	if vpnUrl.Scheme == "" {
		vpnUrl.Scheme = "https"
	}

	port := vpnUrl.Port()
	if port == "" {
		if vpnUrl.Scheme == "https" {
			port = "443"
		} else {
			port = "80"
		}
	}
	server := fmt.Sprintf("%s:%s", vpnUrl.Hostname(), port)
	baseURL := fmt.Sprintf("%s://%s", vpnUrl.Scheme, vpnUrl.Host)

	client := core.NewEasyConnectClient(server, baseURL)

	var ip []byte
	if twfId != "" {
		if len(twfId) != 16 {
			panic("len(twfid) should be 16!")
		}
		ip, err = client.LoginByTwfId(twfId)
	} else {
		ip, err = client.Login(username, password)
		if err == core.ERR_NEXT_AUTH_SMS {
			fmt.Print(">>>Please enter your sms code<<<:")
			smsCode := ""
			fmt.Scan(&smsCode)

			ip, err = client.AuthSMSCode(smsCode)
		} else if err == core.ERR_NEXT_AUTH_TOTP {
			TOTPCode := ""

			if totpKey == "" {
				fmt.Print(">>>Please enter your TOTP Auth code<<<:")
				fmt.Scan(&TOTPCode)
			} else {
				TOTPCode, err = totp.GenerateCode(totpKey, time.Now())
				if err != nil {
					panic(err)
				}
				log.Printf("Generated TOTP code %s", TOTPCode)
			}

			ip, err = client.AuthTOTP(TOTPCode)
		}
	}

	if err != nil {
		log.Fatal(err.Error())
	}
	log.Printf("Login success, your IP: %d.%d.%d.%d", ip[0], ip[1], ip[2], ip[3])

	client.ServeSocks5(socksBind, debugDump)

	runtime.KeepAlive(client)
}
