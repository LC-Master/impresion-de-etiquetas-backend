package services

import (
	"strings"
	"testing"
)

func TestZPLBuilderThreeLabelVariants(t *testing.T) {
	builder := NewZPLBuilder()

	regular := builder.BuildLabel(ZPLLabelInput{
		Variant:     LabelVariantRegular,
		Description: "COCA COLA ^XA ~SD20\nREFRESCO ORIGINAL PE",
		Barcode:     "7591127104540",
		SapCode:     "2082146",
		BaseRef:     0.59,
		TaxRef:      0.10,
		FinalRef:    0.69,
		Quantity:    1,
	})
	if !strings.Contains(regular, "^CI28") || !strings.Contains(regular, "^FDTOTAL A PAGAR^FS") {
		t.Fatalf("unexpected regular ZPL:\n%s", regular)
	}
	if strings.Contains(regular, "^XA ~SD20") || strings.Contains(regular, "~SD20") {
		t.Fatalf("expected ZPL control sequences to be sanitized:\n%s", regular)
	}
	if !strings.Contains(regular, "^FDART. 2082146^FS") || !strings.Contains(regular, "^PQ1") {
		t.Fatalf("expected ART. SAP and ^PQ1 in regular ZPL:\n%s", regular)
	}

	promoName := builder.BuildLabel(ZPLLabelInput{
		Variant:     LabelVariantPromoNameOnly,
		PromoName:   "LLEVA 2 PAGA 1",
		Description: "COCA COLA REFRESCO ORIGINAL PE",
		Barcode:     "7591127104540",
		SapCode:     "2082146",
		BaseRef:     0.59,
		TaxRef:      0.10,
		FinalRef:    0.69,
		IssuedAt:    "17/12/2026",
		Quantity:    2,
	})
	if !strings.Contains(promoName, "^FO4,14^A0N,19,18^FR^FB380,1,0,C,0^FDLLEVA 2 PAGA 1^FS") {
		t.Fatalf("expected promo name header in ZPL:\n%s", promoName)
	}
	if !strings.Contains(promoName, "^FO4,207^A0N,21,17^FD7591127104540^FS") ||
		!strings.Contains(promoName, "^FO144,207^A0N,21,17^FB134,1,0,C,0^FDART. 2082146^FS") ||
		!strings.Contains(promoName, "^FO284,207^A0N,21,17^FB100,1,0,R,0^FD17/12/2026^FS") {
		t.Fatalf("expected calibrated 50x30 footer with date in ZPL:\n%s", promoName)
	}
	if !strings.Contains(promoName, "^PQ2") {
		t.Fatalf("expected ^PQ2 in promo name ZPL")
	}

	discount := builder.BuildLabel(ZPLLabelInput{
		Variant:            LabelVariantPromoDiscount,
		Description:        "ELEMENTAL CREM MANOS TE VERDE",
		Barcode:            "7591440409131",
		SapCode:            "2107262",
		BaseRef:            1.95,
		TaxRef:             0.31,
		FinalRef:           2.26,
		RegularRef:         2.83,
		DiscountPercentage: 20,
		Quantity:           1,
	})
	if !strings.Contains(discount, "^FD-20%^FS") || !strings.Contains(discount, "^FDREF. 2,83^FS") || !strings.Contains(discount, "^FDAHORA^FS") {
		t.Fatalf("expected discount elements in ZPL:\n%s", discount)
	}

	zebraRegular := builder.BuildLabel(ZPLLabelInput{
		Variant:     LabelVariantRegular,
		Size:        LabelSize45x25,
		Description: "COCA COLA REFRESCO ORIGINAL PE",
		Barcode:     "7591127104540",
		SapCode:     "2082146",
		BaseRef:     0.59,
		TaxRef:      0.10,
		FinalRef:    0.69,
		IssuedAt:    "17/12/2026",
		Quantity:    1,
	})
	if !strings.Contains(zebraRegular, "^PW400") || !strings.Contains(zebraRegular, "^LL240") || !strings.Contains(zebraRegular, "^LS26") {
		t.Fatalf("expected calibrated 45x25 header (^PW400, ^LL240, ^LS26) in ZPL:\n%s", zebraRegular)
	}
	if !strings.Contains(zebraRegular, "^FO28,191^A0N,18,15^FD7591127104540^FS") ||
		!strings.Contains(zebraRegular, "^FO152,191^A0N,18,15^FB126,1,0,C,0^FDART. 2082146^FS") ||
		!strings.Contains(zebraRegular, "^FO282,191^A0N,18,15^FB90,1,0,R,0^FD17/12/2026^FS") {
		t.Fatalf("expected calibrated 45x25 footer with date in ZPL:\n%s", zebraRegular)
	}
}
