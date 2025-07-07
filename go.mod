module main

go 1.23.10

replace vigener_cipher/vcipher => ./vcipher

require vigener_cipher/vcipher v1.0.0

require (
	golang.org/x/sys v0.33.0 // indirect
	golang.org/x/term v0.32.0 // indirect
)
