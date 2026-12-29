package rotationalcipher

import "strings"

func RotationalCipher(plain string, shiftKey int) string {
    var sb strings.Builder

    shiftKey = ((shiftKey % 26) + 26) % 26

    for _, ch := range plain {
        if ch >= 'a' && ch <= 'z' {
            rem := (ch - 'a' + rune(shiftKey)) % 26
            sb.WriteRune('a' + rem)
        } else if ch >= 'A' && ch <= 'Z' {
            rem := (ch - 'A' + rune(shiftKey)) % 26
            sb.WriteRune('A' + rem)
        } else {
            sb.WriteRune(ch)
        }
    }

    return sb.String()
}