package hashid

import "regexp"

type HashPattern struct {
	Name    string
	Length  int
	Regex   *regexp.Regexp
	Prefix  string
	Example string
}

type HashMatch struct {
	HashType    string
	Confidence  float64
	Description string
}

var patterns = []HashPattern{
	{
		Name:    "MD5",
		Length:  32,
		Regex:   regexp.MustCompile(`^[a-f0-9]{32}$`),
		Example: "8743b52063cd84097a65d1633f5c74f5",
	},
	{
		Name:    "SHA-1",
		Length:  40,
		Regex:   regexp.MustCompile(`^[a-f0-9]{40}$`),
		Example: "b89eaac7e61417341b710b727768294d0e6a277b",
	},
	{
		Name:    "SHA-256",
		Length:  64,
		Regex:   regexp.MustCompile(`^[a-f0-9]{64}$`),
		Example: "127e6fbfe24a750e72930c220a8e138275656b8e5d8f48a98c3c92df2caba935",
	},
	{
		Name:    "SHA-512",
		Length:  128,
		Regex:   regexp.MustCompile(`^[a-f0-9]{128}$`),
		Example: "82a9dda829eb7f8ffe9fbe49e45d47d2dad9664fbb7adf72492e3c81ebd3e29134d9bc12212bf83c6840f10e8246b9db54a4859b7ccd0123d86e5872c1e5082f",
	},
	{
		Name:    "NTLM",
		Length:  32,
		Regex:   regexp.MustCompile(`^[A-F0-9]{32}$`),
		Example: "E520AC67417B31AD25551239520A8B8D",
	},
	{
		Name:    "bcrypt",
		Length:  60,
		Regex:   regexp.MustCompile(`^\$2[ayb]\$.{56}$`),
		Prefix:  "$2",
		Example: "$2a$12$LJ3m4ys3Lk0TSwUhCgBTmuBvQlqJhGQ5PHq3kQmXHqV7cKXOKPHxC",
	},
	{
		Name:    "MySQL4.1/5",
		Length:  41,
		Regex:   regexp.MustCompile(`^\*[a-f0-9]{40}$`),
		Prefix:  "*",
		Example: "*2470c0c06dee42fd1618bb99005adca2ec9d1e19",
	},
	{
		Name:    "WordPress",
		Length:  34,
		Regex:   regexp.MustCompile(`^\$P\$[a-zA-Z0-9./]{31}$`),
		Prefix:  "$P$",
		Example: "$P$B12345678abcdefghijklmnopqrstuv",
	},
	{
		Name:    "CRC32",
		Length:  8,
		Regex:   regexp.MustCompile(`^[a-fA-F0-9]{8}$`),
		Example: "a12b3c4d",
	},
	{
		Name:    "Base64",
		Length:  0,
		Regex:   regexp.MustCompile(`^[A-Za-z0-9+/]+={0,2}$`),
		Example: "dGVzdCBzdHJpbmc=",
	},
}