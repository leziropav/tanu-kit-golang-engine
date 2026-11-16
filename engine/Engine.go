package engine

import (
	"os"
	"os/signal"
	"syscall"
	"time"
)

type Settings struct {
	OnTickerStop func()
	OnSignalNotify func()
	OnTerminated func()
}

var tSign chan os.Signal = make(chan os.Signal,1)
var myChan chan bool = make(chan bool)
var settings Settings = Settings{
	OnTickerStop : func(){},
	OnSignalNotify : func(){},
	OnTerminated : func(){},
}

func ChangeSettings(newSettings Settings) {
	settings = newSettings
}

func Start(mainFunc func()) {
	var ticker *time.Ticker = time.NewTicker(time.Second)
	defer func(){
		settings.OnTickerStop()
		ticker.Stop()
	}()

	signal.Notify(tSign, os.Interrupt, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)

	go func() {
		<-tSign
		settings.OnSignalNotify()
		myChan<-true
	}()

	for {
		select {
		case <-ticker.C :
			mainFunc()
		case <-myChan :
			settings.OnTerminated()
			return
		}
	}
}