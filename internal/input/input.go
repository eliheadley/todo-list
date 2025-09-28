package input

import (
	"bufio"
	"os"
	"regexp"
)

func ReadAndSanitize(pattern *regexp.Regexp) (string, error) {
	reader := bufio.NewReader(os.Stdin)

	// Read user input
	inputString, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}

	// Remove all white spaces
	sanitized := pattern.ReplaceAllString(inputString, "")
	return sanitized, nil
}
