# Go BareBone Engine

A lightweight, robust, and zero-third-party-dependency background barebone eternal loop engine for Go applications featuring built-in graceful shutdown and OS signal handling (`SIGINT`, `SIGTERM`, etc.).

## Features
* **Instance-Isolated:** Designed with struct encapsulation to prevent global state race conditions.
* **Graceful Shutdown:** Automatically captures OS termination signals to clean up resources cleanly.
* **Customizable Lifecycle Hooks:** Callback hooks for ticker stoppage, signal reception, and final termination.
* **Production-Ready:** Safe for long-running daemons, and background workers environments.

---

## EXAMPLE USE

```go
package main

import (
	"fmt"
	"time"
	"github.com/leziropav/tanu-kit-golang/engine"
)

func main() {
	// 1. Initialize the engine instance
	eng := engine.Init()

	// 2. (Optional) Configure lifecycle callbacks if needed
	eng.ChangeSettings(engine.Settings{
		OnTickerStop: func() {
			fmt.Println("[INFO] Ticker successfully stopped.")
		},
		OnSignalNotify: func() {
			fmt.Println("[INFO] Termination signal received from OS.")
		},
		OnTerminated: func() {
			fmt.Println("[INFO] Engine exited cleanly.")
		},
	})

	// 3. Run the engine with the main function to be repeated every second
	eng.Start(func() {
		fmt.Println("Tick-tock running at:", time.Now().Format("15:04:05"))
	})
	}
```

## License
This project is licensed under the MIT License - ._The software is provided "as is", without warranty of any kind._