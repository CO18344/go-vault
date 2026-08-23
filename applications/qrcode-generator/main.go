package main

import (
	"image/png"
	"net/http"
	"text/template"
	
	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/qr"
)

type Page struct {
	Title string
}

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/generator/", viewCodeHandler)
	http.ListenAndServe(":8080", nil)
}

func homeHandler(w1 http.ResponseWriter, r1 *http.Request) {
	p1 := Page{
		Title: "Qr-Code Generator",
	}

	t1, _ := template.ParseFiles("generator.html")
	t1.Execute(w1, p1)
}

func viewCodeHandler(w1 http.ResponseWriter, r1 *http.Request) {
	dataString := r1.FormValue("dataString")

	qrCode, _ := qr.Encode(dataString, qr.L, qr.Auto)
	qrCode, _ = barcode.Scale(qrCode, 512, 512)

	png.Encode(w1, qrCode)
}
