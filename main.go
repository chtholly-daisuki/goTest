package main

import (
	"fmt"
	"log"
	"net/http"
)
func hellohandler(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type","application/json;charset=utf-8")
	w.WriteHeader(http.StatusOK)
	responseBody:=`{"code":200","message:"hello world!test2"}`
	fmt.Fprintln(w,responseBody)//通过w给fmt定向输出
	/*
	responseBode:=[]byte(`{"code":200,"message:"helloworld"}`)
	w.Write(responseBody)
	*/
}
func main(){
	http.HandleFunc("/hello",hellohandler)
	err:=http.ListenAndServe(":8080",nil)
	if err!=nil {
		log.Fatal("服务启动失败:", err)
	}
}