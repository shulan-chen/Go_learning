package loglearning

import (
	"time"

	"git.n.xiaomi.com/miotopen/log"
)

func StartMiotlog() {

	//logger := make(log.Logger)

	log.LoadConfiguration("log-learning/miotlog.xml")
	log.Info("hello")
	log.Error("some error")
	log.Debug("debug message")
	//log.Finest("finest type message")

	log.DebugT("SESSION", "hello~%v", 123)
	// log.InfoT("FLOWTOKEN", format, args)
	// log.WarnT("xxxxx", format, args)
	// log.ErrorT("yyyyy", format, args)

	//

	time.Sleep(time.Second * 3)
}
