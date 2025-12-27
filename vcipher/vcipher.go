// vigener_cipher/vcipher/vcipher.go
//
// Пакет vcipher реализует функции шифрования и дешифрования
// пароля пользователя шифром Виженера на полном наборе ASCII-символов.
package vcipher

import (
	"fmt"
	"os/exec"
	"syscall"

	"golang.org/x/term"
)

// EncryptAndShow запрашивает у пользователя мастер‑пароль и секретный ключ,
// шифрует мастер‑пароль, копирует результат в буфер обмена или выводит в консоль.
func EncryptAndShow() {
	var masterPass []byte
	var secretKey []byte

	// Ввод мастер‑пароля с проверкой длины (не менее 8 символов)
	for {
		fmt.Print("Set your master password: ")
		masterPass, _ = term.ReadPassword(int(syscall.Stdin))
		fmt.Println()
		if len(masterPass) < 8 {
			fmt.Println("The master password must consist of at least 8 characters.")
			continue
		}
		break
	}

	// Ввод секретного ключа с проверкой длины (не менее 4 символов)
	for {
		fmt.Print("Set secret key: ")
		secretKey, _ = term.ReadPassword(int(syscall.Stdin))
		fmt.Println()
		if len(secretKey) < 4 {
			fmt.Println("The secret key must consist of at least 4 characters.")
			continue
		}
		break
	}

	// После завершения функции очищаем срезы с паролями
	defer func() {
		clearBytes(masterPass)
		clearBytes(secretKey)
	}()

	// Форматируем ключ в длину мастер‑пароля и выполняем шифрование
	formattedSecretKey := formattingSecretKey(masterPass, secretKey)
	encryptedCode := encryptCode(masterPass, formattedSecretKey)

	// Копируем результат в буфер обмена или печатаем в консоль
	if err := copyToClipboard(string(encryptedCode)); err != nil {
		fmt.Printf("\nFailed to copy to clipboard: %v\n", err)
		fmt.Printf("\nEncrypted code: \033[32m%s\033[0m\n", string(encryptedCode))
	} else {
		fmt.Printf("\n\033[32mPassword copied to clipboard!\033[0m\n")
	}
}

// DecryptAndShow запрашивает у пользователя зашифрованный код и секретный ключ,
// дешифрует код, копирует мастер‑пароль в буфер обмена или выводит в консоль.
func DecryptAndShow() {
	var encryptedCode []byte
	var secretKey []byte

	// Ввод зашифрованного кода с проверкой длины (не менее 8 символов)
	for {
		fmt.Print("Set your encryption code: ")
		encryptedCode, _ = term.ReadPassword(int(syscall.Stdin))
		fmt.Println()
		if len(encryptedCode) < 8 {
			fmt.Println("The encryption code must consist of at least 8 characters.")
			continue
		}
		break
	}

	// Ввод секретного ключа с проверкой длины (не менее 4 символов)
	for {
		fmt.Print("Set secret key: ")
		secretKey, _ = term.ReadPassword(int(syscall.Stdin))
		fmt.Println()
		if len(secretKey) < 4 {
			fmt.Println("The secret key must consist of at least 4 characters.")
			continue
		}
		break
	}

	// Очищаем данные после работы
	defer func() {
		clearBytes(encryptedCode)
		clearBytes(secretKey)
	}()

	// Форматируем ключ и выполняем дешифрование
	formattedSecretKey := formattingSecretKey(encryptedCode, secretKey)
	decryptedCode := decryptCode(encryptedCode, formattedSecretKey)

	// Копируем результат или выводим в консоль
	if err := copyToClipboard(string(decryptedCode)); err != nil {
		fmt.Printf("\nFailed to copy to clipboard: %v\n", err)
		fmt.Printf("\nMaster password: \033[32m%s\033[0m\n", string(decryptedCode))
	} else {
		fmt.Printf("\n\033[32mPassword copied to clipboard!\033[0m\n")
	}
}

// encryptCode выполняет шифрование каждого байта мастер‑пароля
// по соответствующему байту отформатированного ключа.
func encryptCode(masterPass []byte, secretKey []byte) []rune {
	var result []rune
	for i := range masterPass {
		result = append(result, encryption(rune(masterPass[i]), rune(secretKey[i])))
	}
	return result
}

// decryptCode выполняет обратную операцию шифрования (дешифрование).
func decryptCode(cipher []byte, secretKey []byte) []rune {
	var result []rune
	for i := range cipher {
		result = append(result, decryption(rune(cipher[i]), rune(secretKey[i])))
	}
	return result
}

// encryption возвращает символ, полученный по формуле Виженера
// с диапазоном ASCII [32–126] (95 символов).
func encryption(mpChar, keyChar rune) rune {
	return ((mpChar+keyChar-64)%95 + 32)
}

// decryption возвращает исходный символ по обратной формуле Виженера.
func decryption(encChar, keyChar rune) rune {
	return ((encChar-keyChar+95)%95 + 32)
}

// formattingSecretKey расширяет или обрезает секретный ключ до длины данных.
func formattingSecretKey(data []byte, key []byte) []byte {
	formatted := make([]byte, len(data))
	for i := range data {
		formatted[i] = key[i%len(key)]
	}
	return formatted
}

// copyToClipboard копирует переданный текст в буфер обмена через xclip.
func copyToClipboard(text string) error {
	if _, err := exec.LookPath("xclip"); err != nil {
		return fmt.Errorf("xclip not found. Install with: sudo apt install xclip")
	}
	cmd := exec.Command("xclip", "-selection", "clipboard")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	if _, err := stdin.Write([]byte(text)); err != nil {
		return err
	}
	stdin.Close()
	return cmd.Wait()
}

// clearBytes обнуляет срез байтов для безопасного удаления секретных данных из памяти.
func clearBytes(b []byte) {
	for i := range b {
		b[i] = 0
	}
}
