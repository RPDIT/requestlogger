
package requestlogger 

import (
	"fmt"
	"net/http"
	"time"
	"example.com/request_logger"
)


func Logger(next http.Handler) http.HandlerFunc{
   red := "033[31m"
	 green := "\033[32m"
	 blue := "\033[34m"
	 reset := "\033[0m"
	 return  http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
   next.ServeHTTP(w,r)
     fmt.Printf(red + "%v" + reset + " - " + green + "%v" + reset + " | " + red       +"%v " + green + "Request " + reset + "== " + blue + "%v " + reset + "=> " + blue + "%v%v\n" + reset, DateString(), TimeString(), r.Method, r.RemoteAddr, r.URL.Host, r.URL.Path)
 })
}

func TimeString() string {
	t := time.Now()
	hour, minute, second := t.Clock()
	return fmt.Sprintf("%v:%v:%v", hour, minute, second)
}

func DateString() string {
	d := time.Now()
	year, month, day := d.Date()
	return fmt.Sprintf("%v %v, %v", month, day, year)
}

func ServerString(hostname string) string {
	return fmt.Sprintf("Server Up at %v\n-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=\n", hostname)
}
