package loglearning

import (
	"log"
	"time"

	"github.com/cihub/seelog"
)

func Start() {
	logger, err := seelog.LoggerFromConfigAsFile("./seelog/log.xml")
	if err != nil {
		log.Fatal("Error loading log config:", err)
	}
	// 替换全局 logger（可选）
	seelog.ReplaceLogger(logger)

	//defer seelog.Flush()

	// 使用
	seelog.Info("Application started\n")
	//seelog.Flush()
	seelog.Debugf("Debug info: user=%s", "alice\n")
	//seelog.Flush()
	seelog.Warn("This is a warning\n")
	seelog.Flush()
	time.Sleep(time.Second * 3)
}
