package handlers

import (
	"errors"
	"net/http"

	"github.com/alexbrainman/printer"
	"github.com/labstack/echo/v5"
)

type PrinterHandler struct{}

func NewPrinterHandler() *PrinterHandler {
	return &PrinterHandler{}
}

func (h *PrinterHandler) Print(c *echo.Context) error {
	zpl := `^POI
^LH0,0

^FO20,15^ADN,18,10^FDCOCA COLA REFRESCO ORIGINAL^FS
^FO20,38^ADN,18,10^FDPE^FS
^FO20,62^ADN,18,10^FDREF. 0,59 + iva REF. 0,10^FS
^FO20,95^ADN,18,10^FDTOTAL A PAGAR:^FS
^FO20,138^ADN,24,14^FDREF.^FS
^FO95,120^ADN,54,30^FD0,69^FS
^FO20,205^ADN,18,10^FD7591127104540^FS
^FO280,205^ADN,18,10^FD2082146^FS

^PQ1
^XZ


zpl promo 
^XA
^PW400
^LL240
^POI
^LH0,0

; 1. Franja negra superior con texto blanco invertido
^FO0,0^GB400,28,28^FS
^FO0,5^ADN,18,10^FR^FB400,1,0,C^FDDESCUENTO 20%^FS

; 2. Descripción del producto en dos líneas
^FO15,35^ADN,18,10^FDELEMENTAL CREM MANOS TE^FS
^FO15,55^ADN,18,10^FDVERDE^FS
^FO15,76^ADN,18,10^FDREF. 1,95 + iva REF. 0,31^FS

; 3. Precio anterior tachado con la barra horizontal
^FO15,105^ADN,18,10^FDTOTAL REF. 2,83^FS
^FO15,113^GB200,3,3^FS

; 4. Precio promocional destacado al lado de REF.
^FO15,152^ADN,24,14^FDREF.^FS
^FO90,135^ADN,54,30^FD2,26^FS

; 5. Códigos inferiores
^FO15,205^ADN,18,10^FD7591440409131^FS
^FO280,205^ADN,18,10^FD2107262^FS

^PQ1
^XZ`
	if err := printZPL("ZDesigner ZT230-200dpi ZPL", zpl); err != nil {
		return c.JSON(http.StatusBadRequest, err)
	}

	return c.JSON(http.StatusOK, "impresion realizada")
}

func (h *PrinterHandler) GetPrinters(c *echo.Context) error {
	names, err := printer.ReadNames()
	if err != nil {
		return c.JSON(http.StatusBadRequest, err)
	}
	return c.JSON(http.StatusOK, names)
}

func printZPL(printerName string, zpl string) error {
	if len(zpl) == 0 {
		return errors.New("el contenido ZPL está vacío")
	}

	p, err := printer.Open(printerName)
	if err != nil {
		return err
	}
	defer p.Close()

	if err := p.StartDocument("ZPL Print Job", "RAW"); err != nil {
		return err
	}
	defer p.EndDocument()

	if err := p.StartPage(); err != nil {
		return err
	}
	defer p.EndPage()

	_, err = p.Write([]byte(zpl))
	return err
}
