package engine

import (
	"os"
	"os/signal"
	"syscall"
	"time"
)

type coreType struct {
	tSign chan os.Signal
	myChan chan bool
	settings Settings
}

type Settings struct {
	OnTickerStop func()
	OnSignalNotify func()
	OnTerminated func()
}

func Init() coreType {
	var instance coreType = coreType{
		tSign : make(chan os.Signal,1),
		myChan : make(chan bool),
		settings : Settings{
			OnTickerStop : func(){},
			OnSignalNotify : func(){},
			OnTerminated : func(){},
		},
	}

	return instance
}

func (e * coreType) ChangeSettings(newSettings Settings) {
	e.settings = newSettings
}

func (e * coreType) Start(mainFunc func()) {
	var ticker *time.Ticker = time.NewTicker(time.Second)
	defer func(){
		e.settings.OnTickerStop()
		ticker.Stop()
	}()

	signal.Notify(e.tSign, os.Interrupt, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)

	go func() {
		<-e.tSign
		e.settings.OnSignalNotify()
		e.myChan<-true
	}()

	for {
		select {
		case <-ticker.C :
			mainFunc()
		case <-e.myChan :
			e.settings.OnTerminated()
			return
		}
	}
}