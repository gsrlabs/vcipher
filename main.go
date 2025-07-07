// cmd/vigener_cipher/main.go
//
// Программа — консольная утилита для шифрования и дешифрования пароля
// с помощью шифра Виженера на полном наборе символов ASCII.
package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"vigener_cipher/vcipher"
)

func main() {
	// Создаём ридер для чтения ввода пользователя
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("Enter '1' to encrypt your master password!")
		fmt.Println("Enter '2' to decrypt your encrypted password!")
		fmt.Println("Or any other key to exit...")

		fmt.Print("Your choice: ")
		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Error reading input:", err)
			return
		}
		input = strings.TrimSpace(input)

		// Выбор режима работы: шифрование или дешифрование
		switch input {
		case "1":
			vcipher.EncryptAndShow()
		case "2":
			vcipher.DecryptAndShow()
		default:
			clearClipboardAndTerminal()
			return
		}

		// Спрашиваем, продолжать ли работу
		fmt.Print("\nDo you want to continue? (Enter '1' to continue, any other key to exit and clear the buffer): ")
		cont, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Error reading input:", err)
			return
		}
		cont = strings.TrimSpace(cont)

		if cont != "1" {
			clearClipboardAndTerminal()
			break
		}
	}
}

// clearClipboardAndTerminal очищает буфер обмена (clipboard) и сбрасывает отображение терминала.
func clearClipboardAndTerminal() {
	// Сбрасываем содержимое clipboard через xclip
	exec.Command("xclip", "-selection", "clipboard", "/dev/null").Run()
	// ANSI-коды для очистки терминала и возврата курсора в начало
	fmt.Print("\033[H\033[2J")
}


