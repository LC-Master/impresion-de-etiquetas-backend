//go:build windows

package handlers

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/alexbrainman/printer"
	"github.com/labstack/echo/v5"
)

type PrinterHandler struct{}

func NewPrinterHandler() *PrinterHandler {
	return &PrinterHandler{}
}

func (h *PrinterHandler) Print(c *echo.Context) error {
	zpl := `^XA
^CI28
^PW400
^LL240
^POI
^LH0,0

^FO22,10^GC78,39,B^FS
^FO26,14^FR^GC70,2,B^FS
^FO22,25^A0N,13,13^FR^FB78,1,0,C,0^FDDCTO.^FS
^FO22,41^A0N,27,23^FR^FB78,1,0,C,0^FD-20%^FS

^FO108,10^GB270,2,2^FS
^FO326,10^GB52,4,4^FS
^FO108,18^A0N,20,19^FB270,2,2,L,0^FDELEMENTAL CREM MANOS TE VERDE^FS
^FO108,66^GB4,15,4^FS
^FO117,66^A0N,15,15^FB261,1,0,L,0^FDREF. 1,95 + IVA REF. 0,31^FS

^FO22,91^GB356,1,1^FS

^FO22,99^A0N,13,13^FDTOTAL ANTES^FS
^FO22,117^A0N,25,22^FDREF. 2,83^FS
^FO22,116^GD102,26,3,B,L^FS
^FO22,153^GB104,26,26,,1^FS
^FO20,162^FR^GC8,4,B^FS
^FO120,162^FR^GC8,4,B^FS
^FO22,159^A0N,15,15^FR^FB104,1,0,C,0^FDOFERTA^FS

^FO135,100^GB1,80,1^FS
^FO142,102^A0N,13,13^FDPAGO^FS
^FO142,116^A0N,13,13^FDFINAL^FS
^FO142,138^A0N,24,21^FDREF.^FS
^FO192,98^A0N,86,64^FB102,1,0,R,0^FD2,^FS
^FO298,101^A0N,46,38^FB80,1,0,L,0^FD26^FS
^FO298,149^GB80,3,3^FS
^FO298,156^GB80,21,2,,1^FS
^FO298,160^A0N,13,13^FB80,1,0,C,0^FDAHORA^FS

^FO22,191^GB356,1,1^FS
^FO22,190^GB16,3,3^FS
^FO362,190^GB16,3,3^FS
^FO22,198^GB36,16,16,,1^FS
^FO22,201^A0N,12,12^FR^FB36,1,0,C,0^FDEAN^FS
^FO63,199^A0N,17,16^FD7591440409131^FS
^FO256,198^GB36,16,16,,1^FS
^FO256,201^A0N,12,12^FR^FB36,1,0,C,0^FDART^FS
^FO296,199^A0N,17,16^FB82,1,0,R,0^FD2107262^FS

^PQ1
^XZ`
	if err := printZPL("ZDesigner ZT230-200dpi ZPL", zpl); err != nil {
		slog.Error("failed to print ZPL", "error", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, "impresion realizada")
}

func (h *PrinterHandler) GetPrinters(c *echo.Context) error {
	names, err := printer.ReadNames()
	if err != nil {
		slog.Error("failed to read printers", "error", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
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

	if err := p.StartPage(); err != nil {
		_ = p.EndDocument()
		return err
	}

	n, err := p.Write([]byte(zpl))
	if err != nil {
		_ = p.EndPage()
		_ = p.EndDocument()
		return err
	}

	if err := p.EndPage(); err != nil {
		_ = p.EndDocument()
		return err
	}

	if err := p.EndDocument(); err != nil {
		return err
	}

	slog.Info("ZPL sent to printer", "printer", printerName, "bytes", n)
	return nil
}
