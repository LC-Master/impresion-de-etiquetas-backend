package services

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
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
	IssuedAt           string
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
	issuedAt := SanitizeZPLText(input.IssuedAt, 16)
	if issuedAt == "" {
		issuedAt = formatCurrentLabelDate()
	}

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
		return buildLabel45x25(variant, desc, barcode, sapCode, issuedAt, promoName, baseTaxText, intPart, decPart, input.RegularRef, input.DiscountPercentage, qty)
	}
	return buildLabel50x30(variant, desc, barcode, sapCode, issuedAt, promoName, baseTaxText, intPart, decPart, input.RegularRef, input.DiscountPercentage, qty)
}

func buildLabel50x30(
	variant LabelTemplateVariant,
	desc string,
	barcode string,
	sapCode string,
	issuedAt string,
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
	sb.WriteString("^PW424\n")
	sb.WriteString("^LL240\n")
	sb.WriteString("^LS0\n")
	sb.WriteString("^LT0\n")
	sb.WriteString("^POI\n")
	sb.WriteString("^LH0,0\n\n")

	switch variant {
	case LabelVariantPromoDiscount:
		pct := int(math.Round(discountPct))
		if pct < 0 {
			pct = 0
		}
		sb.WriteString(fmt.Sprintf("^FO4,10^A0N,22,20^FB240,2,2,L,0^FD%s^FS\n", desc))
		sb.WriteString(fmt.Sprintf("^FO4,64^A0N,15,13^FB240,1,0,L,0^FD%s^FS\n\n", baseTaxText))

		sb.WriteString("^FO300,10^GB84,68,68,,2^FS\n")
		sb.WriteString(fmt.Sprintf("^FO300,19^A0N,32,26^FR^FB84,1,0,C,0^FD-%d%%^FS\n", pct))
		sb.WriteString("^FO300,55^A0N,14,14^FR^FB84,1,0,C,0^FDDCTO^FS\n\n")

		sb.WriteString("^FO4,88^GB380,2,2^FS\n\n")

		sb.WriteString("^FO4,100^A0N,15,14^FDANTES^FS\n")
		sb.WriteString(fmt.Sprintf("^FO4,118^A0N,26,23^FDREF. %s^FS\n", formatComma2(regularRef)))
		sb.WriteString("^FO2,129^GB104,2,2^FS\n")
		sb.WriteString("^FO4,154^A0N,32,28^FDREF.^FS\n\n")

		sb.WriteString(fmt.Sprintf("^FO110,96^A0N,104,84^FB196,1,0,R,0^FD%s,^FS\n", intPart))
		sb.WriteString(fmt.Sprintf("^FO310,102^A0N,54,46^FB74,1,0,L,0^FD%s^FS\n", decPart))
		sb.WriteString("^FO312,156^GB60,3,3^FS\n")
		sb.WriteString("^FO312,166^A0N,16,15^FB60,1,0,C,0^FDAHORA^FS\n\n")

	case LabelVariantPromoNameOnly:
		if promoName == "" {
			promoName = "PROMOCION"
		}
		sb.WriteString("^FO4,8^GB380,28,28,,1^FS\n")
		sb.WriteString(fmt.Sprintf("^FO4,14^A0N,19,18^FR^FB380,1,0,C,0^FD%s^FS\n\n", promoName))

		sb.WriteString(fmt.Sprintf("^FO4,41^A0N,23,21^FB380,2,2,L,0^FD%s^FS\n", desc))
		sb.WriteString(fmt.Sprintf("^FO4,88^A0N,16,15^FB380,1,0,L,0^FD%s^FS\n\n", baseTaxText))

		sb.WriteString("^FO4,108^GB380,2,2^FS\n\n")

		sb.WriteString("^FO4,118^A0N,15,14^FDTOTAL A PAGAR^FS\n")
		sb.WriteString("^FO4,138^A0N,38,34^FDREF.^FS\n")
		sb.WriteString("^FO4,180^GB50,4,4^FS\n\n")

		sb.WriteString(fmt.Sprintf("^FO110,114^A0N,92,76^FB196,1,0,R,0^FD%s,^FS\n", intPart))
		sb.WriteString(fmt.Sprintf("^FO310,118^A0N,48,42^FB74,1,0,L,0^FD%s^FS\n", decPart))
		sb.WriteString("^FO312,166^GB60,3,3^FS\n\n")

	default:
		sb.WriteString(fmt.Sprintf("^FO4,10^A0N,26,24^FB380,2,2,L,0^FD%s^FS\n", desc))
		sb.WriteString(fmt.Sprintf("^FO4,66^A0N,17,16^FB380,1,0,L,0^FD%s^FS\n\n", baseTaxText))

		sb.WriteString("^FO4,88^GB380,2,2^FS\n\n")

		sb.WriteString("^FO4,102^A0N,16,15^FDTOTAL A PAGAR^FS\n")
		sb.WriteString("^FO4,124^A0N,42,38^FDREF.^FS\n")
		sb.WriteString("^FO4,170^GB54,4,4^FS\n\n")

		sb.WriteString(fmt.Sprintf("^FO110,96^A0N,108,88^FB196,1,0,R,0^FD%s,^FS\n", intPart))
		sb.WriteString(fmt.Sprintf("^FO310,102^A0N,56,48^FB74,1,0,L,0^FD%s^FS\n", decPart))
		sb.WriteString("^FO312,158^GB60,3,3^FS\n\n")
	}

	sb.WriteString("^FO4,200^GB380,2,2^FS\n\n")
	sb.WriteString(fmt.Sprintf("^FO4,207^A0N,21,17^FD%s^FS\n", barcode))
	if sapCode != "" {
		sb.WriteString(fmt.Sprintf("^FO144,207^A0N,21,17^FB134,1,0,C,0^FDART. %s^FS\n", sapCode))
	} else {
		sb.WriteString("^FO144,207^A0N,21,17^FB134,1,0,C,0^FD^FS\n")
	}
	sb.WriteString(fmt.Sprintf("^FO284,207^A0N,21,17^FB100,1,0,R,0^FD%s^FS\n", issuedAt))

	sb.WriteString(fmt.Sprintf("\n^PQ%d\n", qty))
	sb.WriteString("^XZ\n")
	return sb.String()
}

func buildLabel45x25(
	variant LabelTemplateVariant,
	desc string,
	barcode string,
	sapCode string,
	issuedAt string,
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
	sb.WriteString("^LS26\n")
	sb.WriteString("^LT0\n")
	sb.WriteString("^POI\n")
	sb.WriteString("^LH0,0\n\n")

	switch variant {
	case LabelVariantPromoDiscount:
		pct := int(math.Round(discountPct))
		if pct < 0 {
			pct = 0
		}
		sb.WriteString(fmt.Sprintf("^FO28,28^A0N,19,17^FB212,2,2,L,0^FD%s^FS\n", desc))
		sb.WriteString(fmt.Sprintf("^FO28,74^A0N,13,12^FB212,1,0,L,0^FD%s^FS\n\n", baseTaxText))

		sb.WriteString("^FO294,28^GB78,56,56,,2^FS\n")
		sb.WriteString(fmt.Sprintf("^FO294,35^A0N,28,24^FR^FB78,1,0,C,0^FD-%d%%^FS\n", pct))
		sb.WriteString("^FO294,66^A0N,13,13^FR^FB78,1,0,C,0^FDDCTO^FS\n\n")

		sb.WriteString("^FO28,94^GB344,2,2^FS\n\n")

		sb.WriteString("^FO28,101^A0N,13,13^FDANTES^FS\n")
		sb.WriteString(fmt.Sprintf("^FO28,116^A0N,21,19^FDREF. %s^FS\n", formatComma2(regularRef)))
		sb.WriteString("^FO26,126^GB92,2,2^FS\n")
		sb.WriteString("^FO28,144^A0N,26,23^FDREF.^FS\n\n")

		sb.WriteString(fmt.Sprintf("^FO122,99^A0N,78,66^FB176,1,0,R,0^FD%s,^FS\n", intPart))
		sb.WriteString(fmt.Sprintf("^FO302,103^A0N,44,38^FB70,1,0,L,0^FD%s^FS\n", decPart))
		sb.WriteString("^FO304,149^GB52,3,3^FS\n")
		sb.WriteString("^FO304,157^A0N,13,13^FB52,1,0,C,0^FDAHORA^FS\n\n")

	case LabelVariantPromoNameOnly:
		if promoName == "" {
			promoName = "PROMOCION"
		}
		sb.WriteString("^FO28,28^GB344,22,22,,1^FS\n")
		sb.WriteString(fmt.Sprintf("^FO28,32^A0N,16,15^FR^FB344,1,0,C,0^FD%s^FS\n\n", promoName))

		sb.WriteString(fmt.Sprintf("^FO28,54^A0N,19,18^FB344,2,1,L,0^FD%s^FS\n", desc))
		sb.WriteString(fmt.Sprintf("^FO28,94^A0N,13,13^FB344,1,0,L,0^FD%s^FS\n\n", baseTaxText))

		sb.WriteString("^FO28,110^GB344,2,2^FS\n\n")

		sb.WriteString("^FO28,117^A0N,13,13^FDTOTAL A PAGAR^FS\n")
		sb.WriteString("^FO28,133^A0N,32,28^FDREF.^FS\n")
		sb.WriteString("^FO28,168^GB42,4,4^FS\n\n")

		sb.WriteString(fmt.Sprintf("^FO122,114^A0N,66,56^FB176,1,0,R,0^FD%s,^FS\n", intPart))
		sb.WriteString(fmt.Sprintf("^FO302,117^A0N,40,34^FB70,1,0,L,0^FD%s^FS\n", decPart))
		sb.WriteString("^FO304,159^GB52,3,3^FS\n\n")

	default:
		sb.WriteString(fmt.Sprintf("^FO28,28^A0N,22,20^FB344,2,2,L,0^FD%s^FS\n", desc))
		sb.WriteString(fmt.Sprintf("^FO28,76^A0N,14,14^FB344,1,0,L,0^FD%s^FS\n\n", baseTaxText))

		sb.WriteString("^FO28,94^GB344,2,2^FS\n\n")

		sb.WriteString("^FO28,103^A0N,13,13^FDTOTAL A PAGAR^FS\n")
		sb.WriteString("^FO28,120^A0N,34,30^FDREF.^FS\n")
		sb.WriteString("^FO28,158^GB44,4,4^FS\n\n")

		sb.WriteString(fmt.Sprintf("^FO122,99^A0N,78,66^FB176,1,0,R,0^FD%s,^FS\n", intPart))
		sb.WriteString(fmt.Sprintf("^FO302,103^A0N,44,38^FB70,1,0,L,0^FD%s^FS\n", decPart))
		sb.WriteString("^FO304,149^GB52,3,3^FS\n\n")
	}

	sb.WriteString("^FO28,184^GB344,2,2^FS\n\n")
	sb.WriteString(fmt.Sprintf("^FO28,191^A0N,18,15^FD%s^FS\n", barcode))
	if sapCode != "" {
		sb.WriteString(fmt.Sprintf("^FO152,191^A0N,18,15^FB126,1,0,C,0^FDART. %s^FS\n", sapCode))
	} else {
		sb.WriteString("^FO152,191^A0N,18,15^FB126,1,0,C,0^FD^FS\n")
	}
	sb.WriteString(fmt.Sprintf("^FO282,191^A0N,18,15^FB90,1,0,R,0^FD%s^FS\n", issuedAt))

	sb.WriteString(fmt.Sprintf("\n^PQ%d\n", qty))
	sb.WriteString("^XZ\n")
	return sb.String()
}

func formatCurrentLabelDate() string {
	loc, err := time.LoadLocation("America/Caracas")
	if err != nil {
		loc = time.FixedZone("VET", -4*3600)
	}
	return time.Now().In(loc).Format("02/01/2006")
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
