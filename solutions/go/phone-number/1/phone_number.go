package phonenumber

import(
	"strings"
	"errors"
)

func Number(phoneNumber string) (string, error) {
	var sb strings.Builder
	cnt := 0
	for i:= len(phoneNumber)-1; i >= 0; i-- {
		curr := phoneNumber[i]
		if curr >= '0' && curr <= '9'{
			if cnt < 10 {
				sb.WriteByte(curr)
				cnt += 1
			} else if cnt == 10 {
				if curr != '1'{
					return "", errors.New("wrong country code")
				}
				cnt+=1
			} else {
				return "", errors.New("too many digits")
			}
		}else if curr != '-' && curr != ' ' && curr != '(' && curr != ')' && curr != '+' && curr != '.'{
			return "", errors.New("invalid character")
		}
	}
	if sb.Len() < 10 {
		return "", errors.New("too few digits")
	}
	s := sb.String()	
	runes := []rune(s)

    for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
        runes[i], runes[j] = runes[j], runes[i]
    }
	res := string(runes)
	if res[0] == '1' || res[0] == '0'{
		return "", errors.New("invalid area code")
	}
	if res[3] == '1' || res[3] == '0'{
		return "", errors.New("invalid exchange code")
	}
	return res, nil
}

func AreaCode(phoneNumber string) (string, error) {
	num, err := Number(phoneNumber)
	if err != nil {
		return "", err
	}
	return num[:3], nil
}

func Format(phoneNumber string) (string, error) {
	num, err := Number(phoneNumber)
	if err != nil {
		return "", err
	}
	return "("+num[:3]+") "+num[3:6]+"-"+num[6:], nil
}
