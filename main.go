// Command psychro-mix is the entry point of the moist-air state and adiabatic
// mixing toolkit. It exposes the computation core behind a small CLI and an
// HTTP server that also serves an interactive web console.
//
// CLI:
//
//	psychro-mix -state example/summer.json        derive one state
//	psychro-mix -mix   example/mix.json           mix two streams
//	psychro-mix -http :8080                       serve the web console
package main

import (
	"embed"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"psychro-mix/internal/mix"
	"psychro-mix/internal/state"
)

//go:embed web
var webFS embed.FS

//go:embed example/summer.json
var summerJSON []byte

func main() {
	httpAddr := flag.String("http", "", "serve the web console on this address (e.g. :8080)")
	stateFile := flag.String("state", "", "derive a state from a JSON Input file and print it")
	mixFile := flag.String("mix", "", "mix two streams from a JSON MixIn file and print the result")
	flag.Parse()

	if *httpAddr != "" {
		if err := serveHTTP(*httpAddr); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *stateFile != "" {
		if err := runState(*stateFile); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		return
	}
	if *mixFile != "" {
		if err := runMix(*mixFile); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		return
	}
	flag.Usage()
	os.Exit(2)
}

// runState loads a state Input file, derives it and prints the result.
func runState(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var in state.Input
	if err := jsonUnmarshal(data, &in); err != nil {
		return err
	}
	res, err := state.Derive(in)
	if err != nil {
		return err
	}
	fmt.Println(res.String())
	return nil
}

// runMix loads a MixIn file, mixes the streams and prints the result.
func runMix(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var in mix.MixIn
	if err := jsonUnmarshal(data, &in); err != nil {
		return err
	}
	res, err := mix.Mix(in)
	if err != nil {
		return err
	}
	fmt.Println(res.String())
	return nil
}

// serveHTTP wires the API routes and serves the embedded web assets.
func serveHTTP(addr string) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/state", handleState)
	mux.HandleFunc("/api/mix", handleMix)
	mux.HandleFunc("/api/example", handleExample)
	sub, err := fsSub(webFS, "web")
	if err != nil {
		return err
	}
	mux.Handle("/", http.FileServer(http.FS(sub)))
	log.Printf("psychro-mix web console on http://localhost%s", addr)
	return http.ListenAndServe(addr, mux)
}
