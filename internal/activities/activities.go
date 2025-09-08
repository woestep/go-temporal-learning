package activities

import (
	"context"
	"io"
	"net/http"
)

/* Without the following function the initial code would not compile because
the TestGetIP_Success function calls an undefined GetIP function. This is a
placeholder implementation of the GetIP activity that fetches the public IP
address using an external service. In a real-world scenario, this function
would be part of the activities package and would contain the actual logic
you want to test. */

func GetIP(ctx context.Context) (string, error) {
	// test one with a hardcoded IP
	// return "192.168.1.1", nil // Hardcoded for now
	resp, err := http.Get("https://api.ipify.org")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(body), nil
}
