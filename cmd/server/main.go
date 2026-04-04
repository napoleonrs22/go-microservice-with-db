package main

import (
	"log"
	"net/http"
)

func main(){
	srv := &http.Server{
		Addr: ":8080",
		Handler: builHTTPHadnler(),
	}
	log.Println("runnig server %s", srv.Addr)
	
	srv.ListenAndServe()

}