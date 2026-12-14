package services

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"

	"github.com/lc-Master/impresion-etiquetas/internal/domain"
)

type LabelTemplateVariant string

const (
	LabelVariantRegular       LabelTemplateVariant = "regular"
	LabelVariantPromoNameOnly LabelTemplateVariant = "promo_name"
	LabelVariantPromoDiscount LabelTemplateVariant = "promo_discount"
)

type LabelSize string

const (
	LabelSize50x30 LabelSize = "50x30"
	LabelSize45x25 LabelSize = "45x25"
)

func NormalizeLabelSize(raw string) LabelSize {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "45x25", "4.5x2.5", "zebra", "usb":
		return LabelSize45x25
	default:
		return LabelSize50x30
	}
}

type ZPLLabelInput struct {
	Variant            LabelTemplateVariant
	Size               LabelSize
	Description        string
	Barcode            string
	SapCode            string
	BaseRef            float64
	TaxRef             float64
	FinalRef           float64
	PromoName          string
	RegularRef         float64
	DiscountPercentage float64
	Quantity           int
}

type ZPLBuilder interface {
	BuildLabel(input ZPLLabelInput) string
	BuildFromProduct(product domain.ProductConsultant, fallbackBarcode, fallbackSap string, quantity int) string
	BuildFromProductWithSize(product domain.ProductConsultant, fallbackBarcode, fallbackSap string, quantity int, size LabelSize) string
	BuildBatch(inputs []ZPLLabelInput) string
}

type zplBuilder struct{}

func NewZPLBuilder() ZPLBuilder {
	return &zplBuilder{}
}

func SanitizeZPLText(raw string, maxLen int) string {
	var b strings.Builder
	b.Grow(len(raw))
	lastSpace := false
	for _, r := range raw {
		if r == '^' || r == '~' || r == '\r' || r == '\n' || r == '\t' || r < 0x20 || r == 0x7F {
			if !lastSpace && b.Len() > 0 {
				b.WriteByte(' ')
				lastSpace = true
			}
			continue
		}
		if unicode.IsControl(r) {
			continue
		}
		if unicode.IsSpace(r) {
			if !lastSpace && b.Len() > 0 {
				b.WriteByte(' ')
				lastSpace = true
			}
			continue
		}
		b.WriteRune(r)
		lastSpace = false
	}
	cleaned := strings.TrimSpace(b.String())
	if maxLen > 0 {
		runes := []rune(cleaned)
		if len(runes) > maxLen {
			cleaned = strings.TrimSpace(string(runes[:maxLen]))
		}
	}
	return cleaned
}

func SanitizeBarcodeValue(raw string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(raw) {
		if (r >= '0' && r <= '9') || (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || r == '-' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func (z *zplBuilder) BuildFromProduct(product domain.ProductConsultant, fallbackBarcode, fallbackSap string, quantity int) string {
	return z.BuildFromProductWithSize(product, fallbackBarcode, fallbackSap, quantity, LabelSize50x30)
}

func (z *zplBuilder) BuildFromProductWithSize(product domain.ProductConsultant, fallbackBarcode, fallbackSap string, quantity int, size LabelSize) string {
	barcode := fallbackBarcode
	if product.BarCode > 0 {
		barcode = strconv.FormatInt(product.BarCode, 10)
	}
	sapCode := fallbackSap
	if product.ArticleCode > 0 {
		sapCode = strconv.FormatInt(product.ArticleCode, 10)
	}

	regularRef := product.Prices.ReferencePrice
	finalRef := regularRef
	variant := LabelVariantRegular
	promoName := ""
	discountPct := 0.0

	if product.Promotion != nil {
		if product.Promotion.Name != nil {
			promoName = strings.TrimSpace(*product.Promotion.Name)
		}
		if product.Promotion.ReferencePrice != nil && *product.Promotion.ReferencePrice > 0 {
			variant = LabelVariantPromoDiscount
			finalRef = *product.Promotion.ReferencePrice
			if product.Promotion.DiscountPercentage != nil && *product.Promotion.DiscountPercentage > 0 {
				discountPct = *product.Promotion.DiscountPercentage
			} else if regularRef > 0 && regularRef > finalRef {
				discountPct = ((regularRef - finalRef) / regularRef) * 100.0
			}
		} else if promoName != "" {
			variant = LabelVariantPromoNameOnly
		}
	}

	baseRef, taxRef := splitBaseAndTax(finalRef, product.Prices.Tax)

	return z.BuildLabel(ZPLLabelInput{
		Variant:            variant,
		Size:               NormalizeLabelSize(string(size)),
		Description:        product.Description,
		Barcode:            barcode,
		SapCode:            sapCode,
		BaseRef:            baseRef,
		TaxRef:             taxRef,
		FinalRef:           finalRef,
		PromoName:          promoName,
		RegularRef:         regularRef,
		DiscountPercentage: discountPct,
		Quantity:           quantity,
	})
}

func (z *zplBuilder) BuildBatch(inputs []ZPLLabelInput) string {
	var b strings.Builder
	for _, input := range inputs {
		b.WriteString(z.BuildLabel(input))
	}
	return b.String()
}

func (z *zplBuilder) BuildLabel(input ZPLLabelInput) string {
	qty := input.Quantity
	if qty <= 0 {
		qty = 1
	}

	desc := SanitizeZPLText(strings.ToUpper(input.Description), 56)
	if desc == "" {
		desc = "PRODUCTO SIN DESCRIPCION"
	}
	barcode := SanitizeBarcodeValue(input.Barcode)
	sapCode := SanitizeBarcodeValue(input.SapCode)
	promoName := SanitizeZPLText(strings.ToUpper(input.PromoName), 36)

	intPart, decPart := splitDecimalComma(input.FinalRef)
	baseTaxText := fmt.Sprintf("REF. %s + IVA REF. %s", formatComma2(input.BaseRef), formatComma2(input.TaxRef))

	variant := input.Variant
	if variant == "" {
		if input.DiscountPercentage > 0 || (input.RegularRef > 0 && input.RegularRef > input.FinalRef) {
			variant = LabelVariantPromoDiscount
		} else if promoName != "" {
			variant = LabelVariantPromoNameOnly
		} else {
			variant = LabelVariantRegular
		}
	}

	if NormalizeLabelSize(string(input.Size)) == LabelSize45x25 {
		return buildLabel45x25(variant, desc, barcode, sapCode, promoName, baseTaxText, intPart, decPart, input.RegularRef, input.DiscountPercentage, qty)
	}
	return buildLabel50x30(variant, desc, barcode, sapCode, promoName, baseTaxText, intPart, decPart, input.RegularRef, input.DiscountPercentage, qty)
}

func buildLabel50x30(
	variant LabelTemplateVariant,
	desc string,
	barcode string,
	sapCode string,
	promoName string,
	baseTaxText string,
	intPart string,
	decPart string,
	regularRef float64,
	discountPct float64,
	qty int,
) string {
	var sb strings.Builder
	sb.WriteString("^XA\n")
	sb.WriteString("^CI28\n")
	sb.WriteString("^PW400\n")
	sb.WriteString("^LL240\n")
	sb.WriteString("^POI\n")
	sb.WriteString("^LH0,0\n\n")

	switch variant {
	case LabelVariantPromoDiscount:
		pct := int(math.Round(discountPct))
		if pct < 0 {
			pct = 0
		}
		sb.WriteString(fmt.Sprintf("^FO24,14^A0N,20,19^FB250,2,3,L,0^FD%s^FS\n", desc))
		sb.WriteString(fmt.Sprintf("^FO24,65^A0N,15,15^FB250,1,0,L,0^FD%s^FS\n\n", baseTaxText))

		sb.WriteString("^FO288,14^GB88,64,64,,2^FS\n")
		sb.WriteString(fmt.Sprintf("^FO288,23^A0N,32,27^FR^FB88,1,0,C,0^FD-%d%%^FS\n", pct))
		sb.WriteString("^FO288,58^A0N,13,13^FR^FB88,1,0,C,0^FDDCTO^FS\n\n")

		sb.WriteString("^FO24,87^GB352,1,1^FS\n\n")

		sb.WriteString("^FO24,100^A0N,13,13^FDANTES^FS\n")
		sb.WriteString(fmt.Sprintf("^FO24,117^A0N,24,21^FDREF. %s^FS\n", formatComma2(regularRef)))
		sb.WriteString("^FO22,127^GB96,2,2^FS\n")
		sb.WriteString("^FO24,151^A0N,28,25^FDREF.^FS\n\n")

		sb.WriteString(fmt.Sprintf("^FO130,96^A0N,96,78^FB174,1,0,R,0^FD%s,^FS\n", intPart))
		sb.WriteString(fmt.Sprintf("^FO308,101^A0N,50,42^FB68,1,0,L,0^FD%s^FS\n", decPart))
		sb.WriteString("^FO310,150^GB54,3,3^FS\n")
		sb.WriteString("^FO310,160^A0N,14,14^FB54,1,0,C,0^FDAHORA^FS\n\n")

	case LabelVariantPromoNameOnly:
		if promoName == "" {
			promoName = "PROMOCION"
		}
		sb.WriteString("^FO24,10^GB352,24,24,,1^FS\n")
		sb.WriteString(fmt.Sprintf("^FO24,15^A0N,16,16^FR^FB352,1,0,C,0^FD%s^FS\n\n", promoName))

		sb.WriteString(fmt.Sprintf("^FO24,39^A0N,19,18^FB352,2,2,L,0^FD%s^FS\n", desc))
		sb.WriteString(fmt.Sprintf("^FO24,82^A0N,14,14^FB352,1,0,L,0^FD%s^FS\n\n", baseTaxText))

		sb.WriteString("^FO24,100^GB352,1,1^FS\n\n")

		sb.WriteString("^FO24,110^A0N,14,14^FDTOTAL A PAGAR^FS\n")
		sb.WriteString("^FO24,130^A0N,36,32^FDREF.^FS\n")
		sb.WriteString("^FO24,170^GB46,4,4^FS\n\n")

		sb.WriteString(fmt.Sprintf("^FO130,106^A0N,82,68^FB174,1,0,R,0^FD%s,^FS\n", intPart))
		sb.WriteString(fmt.Sprintf("^FO308,110^A0N,44,38^FB68,1,0,L,0^FD%s^FS\n", decPart))
		sb.WriteString("^FO310,155^GB54,3,3^FS\n\n")

	default:
		sb.WriteString(fmt.Sprintf("^FO24,14^A0N,22,20^FB352,2,3,L,0^FD%s^FS\n", desc))
		sb.WriteString(fmt.Sprintf("^FO24,65^A0N,15,15^FB352,1,0,L,0^FD%s^FS\n\n", baseTaxText))

		sb.WriteString("^FO24,87^GB352,1,1^FS\n\n")

		sb.WriteString("^FO24,104^A0N,14,14^FDTOTAL A PAGAR^FS\n")
		sb.WriteString("^FO24,125^A0N,38,34^FDREF.^FS\n")
		sb.WriteString("^FO24,166^GB46,4,4^FS\n\n")

		sb.WriteString(fmt.Sprintf("^FO130,96^A0N,96,78^FB174,1,0,R,0^FD%s,^FS\n", intPart))
		sb.WriteString(fmt.Sprintf("^FO308,101^A0N,50,42^FB68,1,0,L,0^FD%s^FS\n", decPart))
		sb.WriteString("^FO310,150^GB54,3,3^FS\n\n")
	}

	sb.WriteString("^FO24,191^GB352,1,1^FS\n\n")
	sb.WriteString(fmt.Sprintf("^FO24,199^A0N,16,15^FD%s^FS\n", barcode))
	if sapCode != "" {
		sb.WriteString(fmt.Sprintf("^FO246,199^A0N,16,15^FB130,1,0,R,0^FDART. %s^FS\n", sapCode))
	} else {
		sb.WriteString("^FO246,199^A0N,16,15^FB130,1,0,R,0^FD^FS\n")
	}

	sb.WriteString(fmt.Sprintf("\n^PQ%d\n", qty))
	sb.WriteString("^XZ\n")
	return sb.String()
}

func buildLabel45x25(
	variant LabelTemplateVariant,
	desc string,
	barcode string,
	sapCode string,
	promoName string,
	baseTaxText string,
	intPart string,
	decPart string,
	regularRef float64,
	discountPct float64,
	qty int,
) string {
	var sb strings.Builder
	sb.WriteString("^XA\n")
	sb.WriteString("^CI28\n")
	sb.WriteString("^PW360\n")
	sb.WriteString("^LL200\n")
	sb.WriteString("^POI\n")
	sb.WriteString("^LH0,0\n\n")

	switch variant {
	case LabelVariantPromoDiscount:
		pct := int(math.Round(discountPct))
		if pct < 0 {
			pct = 0
		}
		sb.WriteString(fmt.Sprintf("^FO22,12^A0N,20,18^FB222,2,2,L,0^FD%s^FS\n", desc))
		sb.WriteString(fmt.Sprintf("^FO22,58^A0N,14,14^FB222,1,0,L,0^FD%s^FS\n\n", baseTaxText))

		sb.WriteString("^FO254,12^GB84,58,58,,2^FS\n")
		sb.WriteString(fmt.Sprintf("^FO254,20^A0N,30,26^FR^FB84,1,0,C,0^FD-%d%%^FS\n", pct))
		sb.WriteString("^FO254,51^A0N,13,13^FR^FB84,1,0,C,0^FDDCTO^FS\n\n")

		sb.WriteString("^FO22,76^GB316,1,1^FS\n\n")

		sb.WriteString("^FO22,84^A0N,13,13^FDANTES^FS\n")
		sb.WriteString(fmt.Sprintf("^FO22,99^A0N,22,20^FDREF. %s^FS\n", formatComma2(regularRef)))
		sb.WriteString("^FO20,109^GB90,2,2^FS\n")
		sb.WriteString("^FO22,128^A0N,27,24^FDREF.^FS\n\n")

		sb.WriteString(fmt.Sprintf("^FO112,80^A0N,80,68^FB156,1,0,R,0^FD%s,^FS\n", intPart))
		sb.WriteString(fmt.Sprintf("^FO272,84^A0N,46,38^FB66,1,0,L,0^FD%s^FS\n", decPart))
		sb.WriteString("^FO274,130^GB50,3,3^FS\n")
		sb.WriteString("^FO274,138^A0N,14,14^FB50,1,0,C,0^FDAHORA^FS\n\n")

	case LabelVariantPromoNameOnly:
		if promoName == "" {
			promoName = "PROMOCION"
		}
		sb.WriteString("^FO22,10^GB316,22,22,,1^FS\n")
		sb.WriteString(fmt.Sprintf("^FO22,14^A0N,16,16^FR^FB316,1,0,C,0^FD%s^FS\n\n", promoName))

		sb.WriteString(fmt.Sprintf("^FO22,36^A0N,19,18^FB316,2,1,L,0^FD%s^FS\n", desc))
		sb.WriteString(fmt.Sprintf("^FO22,74^A0N,14,14^FB316,1,0,L,0^FD%s^FS\n\n", baseTaxText))

		sb.WriteString("^FO22,90^GB316,1,1^FS\n\n")

		sb.WriteString("^FO22,96^A0N,14,14^FDTOTAL A PAGAR^FS\n")
		sb.WriteString("^FO22,113^A0N,34,30^FDREF.^FS\n")
		sb.WriteString("^FO22,149^GB44,4,4^FS\n\n")

		sb.WriteString(fmt.Sprintf("^FO112,93^A0N,68,58^FB156,1,0,R,0^FD%s,^FS\n", intPart))
		sb.WriteString(fmt.Sprintf("^FO272,96^A0N,42,35^FB66,1,0,L,0^FD%s^FS\n", decPart))
		sb.WriteString("^FO274,138^GB50,3,3^FS\n\n")

	default:
		sb.WriteString(fmt.Sprintf("^FO22,12^A0N,22,20^FB316,2,2,L,0^FD%s^FS\n", desc))
		sb.WriteString(fmt.Sprintf("^FO22,58^A0N,15,15^FB316,1,0,L,0^FD%s^FS\n\n", baseTaxText))

		sb.WriteString("^FO22,76^GB316,1,1^FS\n\n")

		sb.WriteString("^FO22,86^A0N,14,14^FDTOTAL A PAGAR^FS\n")
		sb.WriteString("^FO22,104^A0N,36,32^FDREF.^FS\n")
		sb.WriteString("^FO22,143^GB44,4,4^FS\n\n")

		sb.WriteString(fmt.Sprintf("^FO112,80^A0N,80,68^FB156,1,0,R,0^FD%s,^FS\n", intPart))
		sb.WriteString(fmt.Sprintf("^FO272,84^A0N,46,38^FB66,1,0,L,0^FD%s^FS\n", decPart))
		sb.WriteString("^FO274,130^GB50,3,3^FS\n\n")
	}

	sb.WriteString("^FO22,162^GB316,1,1^FS\n\n")
	sb.WriteString(fmt.Sprintf("^FO22,168^A0N,16,15^FD%s^FS\n", barcode))
	if sapCode != "" {
		sb.WriteString(fmt.Sprintf("^FO208,168^A0N,16,15^FB130,1,0,R,0^FDART. %s^FS\n", sapCode))
	} else {
		sb.WriteString("^FO208,168^A0N,16,15^FB130,1,0,R,0^FD^FS\n")
	}

	sb.WriteString(fmt.Sprintf("\n^PQ%d\n", qty))
	sb.WriteString("^XZ\n")
	return sb.String()
}

func splitBaseAndTax(finalRef float64, taxRate float64) (float64, float64) {
	if finalRef <= 0 {
		return 0, 0
	}
	if taxRate <= 0 {
		return round2(finalRef), 0
	}
	base := round2(finalRef / (1.0 + taxRate/100.0))
	tax := round2(finalRef - base)
	if tax < 0 {
		tax = 0
	}
	return base, tax
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func splitDecimalComma(v float64) (string, string) {
	if v < 0 {
		v = 0
	}
	formatted := fmt.Sprintf("%.2f", v)
	parts := strings.Split(formatted, ".")
	if len(parts) != 2 {
		return "0", "00"
	}
	return parts[0], parts[1]
}

func formatComma2(v float64) string {
	if v < 0 {
		v = 0
	}
	return strings.ReplaceAll(fmt.Sprintf("%.2f", v), ".", ",")
}
