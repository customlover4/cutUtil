package process

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

var (
	ErrWrongFieldsPattern = errors.New("wrong fields pattern")
	ErrWrongInt           = errors.New("wrong int")
)

func ProcessData(data []string, fields []int, delim string, sep bool) []string {
	var result []string

	for _, l := range data {
		splitData := strings.Split(l, delim)
		r := make([]string, 0, len(splitData)*2)

		// if after strings.Split we will not find out delimeter 
		// and len of new data is 1, 
		// if we have sep flag, we will not output this values
		if len(splitData) == 1 && sep {
			continue
		}
		for _, field := range fields {
			if (field - 1) < len(splitData) {
				r = append(r, splitData[field-1])
			}
		}
		// if we didn't set fields flag, we output all fields of line
		if len(fields) == 0 {
			r = append(r, splitData...)
		}

		if len(r) != 0 {
			result = append(result, strings.Join(r, delim))
		}
	}

	return result
}

func ParseFieldsFlag(f string) ([]int, error) {
	if f == "-" {
		return []int{}, nil
	}

	result := make([]int, 0, 5)

	// if fields flag is solo digit, we will just proccess only 1 field
	if !strings.Contains(f, ",") && !strings.Contains(f, "-") {
		intValue, err := strconv.ParseInt(f, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrWrongInt, err)
		}
		result = append(result, int(intValue))
		return result, nil
	}

	val := ""

	for i := 0; i < len(f); i++ {
		r := rune(f[i])

		// in start of fields always we have num
		if unicode.IsDigit(r) {
			val += string(r)
			continue
		}

		if val == "" {
			return nil, ErrWrongFieldsPattern
		}

		// after first num we have or ',' and this is solo number
		// or '-' and this is range
		// if this pattern have smth other we throw error
		switch r {
		case '-':
			i++ // move iterator to secondNum (firstNum-SecondNum)
			secondValue := ""
			for ; i < len(f) && unicode.IsDigit(rune(f[i])); i++ {
				secondValue += string(f[i])
			}
			if secondValue == "" {
				return nil, ErrWrongFieldsPattern
			}

			firstIntValue, err := strconv.ParseInt(val, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("%w: %w", ErrWrongInt, err)
			}
			secondIntValue, err := strconv.ParseInt(secondValue, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("%w: %w", ErrWrongInt, err)
			}
			for j := firstIntValue; j <= secondIntValue; j++ {
				result = append(result, int(j))
			}

		case ',':
			intValue, err := strconv.ParseInt(val, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("%w: %w", ErrWrongInt, err)
			}
			result = append(result, int(intValue))
		default:
			return nil, ErrWrongFieldsPattern
		}

		// if we successfull process ',' and '-' we should clean our val var
		val = ""
	}

	if val != "" {
		intValue, err := strconv.ParseInt(val, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrWrongInt, err)
		}
		result = append(result, int(intValue))
	}

	return result, nil
}
