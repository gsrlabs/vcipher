package main

import (
	"bufio"
	"fmt"
	"os"
	"syscall"
	"strings"

	"golang.org/x/term"
)

func main() {

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("Enter '1' to set your master password!")
		fmt.Println("Enter '2' to get your master password!")
		fmt.Println("Or any other key to exit...")

		fmt.Print("Your choice: ")
		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Error reading input:", err)
			return
		}
		input = strings.TrimSpace(input)

		switch input {
		case "1":
			encryptAndShow()
		case "2":
			decryptAndShow()
		default:
			fmt.Println("Exiting...")
			return
		}

		fmt.Print("\nDo you want to continue? (Enter '1' to continue, any other key to exit): ")
		cont, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Error reading input:", err)
			return
		}
		cont = strings.TrimSpace(cont)

		if cont != "1" {
			fmt.Println("Exiting...")
			break
		}
	}

}

func encryptAndShow() {

	

	fmt.Print("Set your master password: ")
	masterPass, _ := term.ReadPassword(int(syscall.Stdin))
	fmt.Println()

	fmt.Print("Set secret key: ")
	secretKey, _ := term.ReadPassword(int(syscall.Stdin))
	fmt.Println()

	// if len(masterPass) < 8 || len(inputSecretKey) < 4 {
	// 	fmt.Println("Слишком короткий пароль")
	// 	 return
	// }

	formattedSecretKey := formattingSecretKey(masterPass, secretKey)

	cipher := encryptCode(masterPass, formattedSecretKey)

	fmt.Println("Encryption code:", string(cipher))
}


func encryptCode(masterPass []byte, secretKey []byte) []rune {

	var encryptCode []rune
	for i := range masterPass {
		encryptCode = append(encryptCode, encryption(rune(masterPass[i]), rune(secretKey[i])))
	}
	return encryptCode
}

func encryption(masterPassChar rune, secretKeyChar rune) rune {
	result := ((masterPassChar + secretKeyChar - 64) % 95) + 32
	return rune(result)
}

func decryptAndShow() {
	fmt.Print("Set your the encryption code: ")
	cipherCode, _ := term.ReadPassword(int(syscall.Stdin))
	fmt.Println()

	fmt.Print("Set secret key: ")
	inputSecretKey, _ := term.ReadPassword(int(syscall.Stdin))
	fmt.Println()

	secretKey := formattingSecretKey(cipherCode, inputSecretKey)

	decrypt := decryptCode(cipherCode, secretKey)
	fmt.Println("Master password:", string(decrypt))
}

func decryptCode(cipher []byte, secretKey []byte) []rune {
	var masterPass []rune
	for i := range cipher {
		masterPass = append(masterPass, decryption(rune(cipher[i]), rune(secretKey[i])))
	}
	return masterPass
}

func decryption(cipherCodeChar rune, secretKeyChar rune) rune {
	result := ((cipherCodeChar - secretKeyChar + 95) % 95) + 32
	return rune(result)
}

func formattingSecretKey(masterPass []byte, secretKey []byte) []byte {
	formattedSecretKey := secretKey
	if len(secretKey) < len(masterPass) {
		for {
			formattedSecretKey = append(formattedSecretKey, formattedSecretKey...)
			if len(formattedSecretKey) >= len(masterPass) {
				break
			}
		}
	}
	if len(formattedSecretKey) > len(masterPass) {
		formattedSecretKey = formattedSecretKey[:len(masterPass)]
	}

	return formattedSecretKey
}
