package main

import (
	"encoding/hex"
	"fmt"
	"github.com/go-routeros/routeros"
	"golang.org/x/text/encoding/unicode"
	"log"
	"os"
	"strconv"
)

func main() {
	if len(os.Args)-1 < 3 {
		log.Fatal("Usage: \"sms-modem address user password\"")
	}

	var (
		Addr = os.Args[1]
		User = os.Args[2]
		Pass = os.Args[3]
	)

	client, err := routeros.Dial(Addr, User, Pass)
	if err != nil {
		fmt.Printf("Connection error: %s", err)
		return
	}
	defer client.Close()

	reply, err := client.Run("/tool/sms/inbox/print")
	if err != nil {
		fmt.Printf("Ошибка чтения ответа: %s", err)
	}

	var lensOutPut int
	if len(os.Args)-1 == 4 {
		lensOutPut, err = strconv.Atoi(os.Args[4])
		if err != nil {
			fmt.Printf("Ivalid optional argiments \"lens\", messaage err: %s", err)
			return
		}
	}

	i := 0
	for _, msg := range reply.Re {
		if i == lensOutPut && lensOutPut != 0 {
			return
		}

		sms, err := decodeUCS2(msg.List[6].Value)
		if err != nil {
			log.Fatal(err.Error())
			i++
			continue
		}
		fmt.Printf("From: %s\nMessage: %s\n\n", msg.List[2].Value, sms)
		i++
	}
}
func decodeUCS2(hexStr string) (string, error) {
	bytes, err := hex.DecodeString(hexStr)
	if err != nil {
		return "", err
	}
	decoder := unicode.UTF16(unicode.BigEndian, unicode.IgnoreBOM).NewDecoder()
	decoded, err := decoder.Bytes(bytes)
	return string(decoded), err
}
