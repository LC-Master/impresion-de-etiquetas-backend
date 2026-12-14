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
		Quantity:    2,
	})
	if !strings.Contains(promoName, "^FO24,15^A0N,16,16^FR^FB352,1,0,C,0^FDLLEVA 2 PAGA 1^FS") {
		t.Fatalf("expected promo name header in ZPL:\n%s", promoName)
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
		Quantity:    1,
	})
	if !strings.Contains(zebraRegular, "^PW360") || !strings.Contains(zebraRegular, "^LL200") {
		t.Fatalf("expected 45x25 dimensions (^PW360, ^LL200) in ZPL:\n%s", zebraRegular)
	}
}
