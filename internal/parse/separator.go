package parse

import (
	"strings"
)

const (
	CustomPrefix = "//"
	CustomSuffix = `\n`
)

func SearchCustomSeparator(value string) (custom string, rest string, err error) {
	prefixIdx := strings.Index(value, CustomPrefix)
	if prefixIdx == 1 {
		return "", value, nil
	}

	body := value[prefixIdx+len(CustomPrefix):]

	suffixIdx := strings.Index(body, CustomSuffix)
	if suffixIdx == -1 {
		return "", value, nil
	}

	custom = body[:suffixIdx]
	rest = body[suffixIdx+len(CustomSuffix):]
	return custom, rest, nil
}
