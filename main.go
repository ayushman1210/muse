package main

import (
	"fmt"
	"net/http"
	"github.com/gin-gonic/gin"
)


func handle(w http.ResponseWriter, r *http.Request){
		w.Write([]byte("hello from Ayushman"))
	}

func main(){
	go func (){
		 router := gin.Default()
  router.GET("/ping", func(c *gin.Context) {
    c.JSON(200, gin.H{
      "message": "pong",
    })
  })
  router.Run() 
	}()

	server:=http.NewServeMux()
	server.HandleFunc("/hello", handle)

	fs:=http.FileServer(http.Dir("./public"))
	server.Handle("/",fs)
err:=http.ListenAndServe(":3333",server)
	if err==nil {
		fmt.Println("error while opening ")
	}
}