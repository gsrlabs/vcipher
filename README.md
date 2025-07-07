# Vigenere Cipher CLI Utility

Утилита для шифрования и дешифрования мастeр‑пароля с помощью шифра Виженера,
использующего полный набор ASCII-символов (от 32 до 126).

## Возможности

- Шифрование строки произвольной длины (минимум 8 символов).
- Дешифрование ранее зашифрованного текста.
- Использование произвольного секретного ключа (минимум 4 символа).
- Копирование результата в буфер обмена (через `xclip` на Linux).
- Очистка буфера обмена и экрана при выходе.

## Требования

- Go 1.18+
- Linux с установленным `xclip`
- Пакет `golang.org/x/term`

## Установка

```bash
git clone https://github.com/ваш-репозиторий/vcipher.git
cd vigener_cipher
go build -o vcip ./cmd/vigener_cipher
~~~

## Использование

```bash
# Запуск утилиты
./vcip
```

При запуске утилита предложит выбрать режим:

1. Шифровать мастер‑пароль
2. Дешифровать код

Далее последует запрос мастер‑пароля (или кода) и секретного ключа.
 Результат автоматически скопируется в буфер обмена (или выведется на экран).

### Пример с шифрованием

```
Enter '1' to encrypt your master password!
Enter '2' to decrypt your encrypted password!
Or any other key to exit...
Your choice: 1
Set your master password: ********
Set secret key: ****

Password copied to clipboard!
```

### Пример с дешифрованием

```
Your choice: 2
Set your encryption code: ********
Set secret key: ****

Password copied to clipboard!
```

## Ошибки и советы

- Если `xclip` не установлен, результат будет выведен в консоль.
- Мастер‑пароль и ключ очищаются из памяти после завершения операции.

## Лицензия

MIT License. См. файл [LICENSE](https://chatgpt.com/---c/LICENSE).

