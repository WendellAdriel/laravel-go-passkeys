// Command sync downloads the latest AAGUID list into aaguid.json. Run it with
// go generate ./internal/aaguids.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

const source = "https://raw.githubusercontent.com/passkeydeveloper/passkey-authenticator-aaguids/main/aaguid.json"

func main() {
	client := http.Client{Timeout: time.Minute}
	res, err := client.Get(source)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		log.Fatalf("fetching %s: %s", source, res.Status)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		log.Fatal(err)
	}
	var authenticators map[string]json.RawMessage
	if err := json.Unmarshal(body, &authenticators); err != nil {
		log.Fatalf("%s isn't an AAGUID list: %v", source, err)
	}

	if err := os.WriteFile("aaguid.json", body, 0o600); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Synced %d AAGUIDs.\n", len(authenticators))
}
