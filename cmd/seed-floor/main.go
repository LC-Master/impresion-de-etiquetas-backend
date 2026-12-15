package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/lc-Master/impresion-etiquetas/internal/config"
	"github.com/lc-Master/impresion-etiquetas/internal/domain"
	"github.com/lc-Master/impresion-etiquetas/internal/platform/database"
	"github.com/lc-Master/impresion-etiquetas/internal/repository"
)

type seedItem struct {
	Barcode     string
	SapCode     string
	Description string
	Quantity    int
}

type seedLevel struct {
	Name  string
	Items []seedItem
}

type seedGondola struct {
	Name   string
	Levels []seedLevel
}

type seedAisle struct {
	Name     string
	Gondolas []seedGondola
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("error cargando configuración: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	db, err := database.NewSQLServerConnection(ctx, &cfg.SQLServerConfig)
	if err != nil {
		log.Fatalf("error conectando a SQL Server: %v", err)
	}
	defer db.Close()

	repo := repository.NewFloorRepository(db)

	data := []seedAisle{
		{
			Name: "Pasillo 01 - Medicamentos",
			Gondolas: []seedGondola{
				{
					Name: "Góndola A - Antigripales",
					Levels: []seedLevel{
						{
							Name: "Nivel 1 Superior",
							Items: []seedItem{
								{Barcode: "7591818215265", SapCode: "2080571", Description: "CLORACE TAB. 500MG-4MG X20", Quantity: 2},
								{Barcode: "1111", SapCode: "2107262", Description: "ELEMENTAL CREM MANOS TE VERDE", Quantity: 1},
								{Barcode: "2222", SapCode: "2082146", Description: "COCA COLA REFRESCO ORIGINAL PE", Quantity: 3},
							},
						},
						{
							Name: "Nivel 2 Ojos",
							Items: []seedItem{
								{Barcode: "7591818215265", SapCode: "2080571", Description: "CLORACE TAB. 500MG-4MG X20", Quantity: 1},
								{Barcode: "2222", SapCode: "2082146", Description: "COCA COLA REFRESCO ORIGINAL PE", Quantity: 2},
							},
						},
						{
							Name:  "Nivel 3 Inferior",
							Items: []seedItem{},
						},
					},
				},
				{
					Name: "Góndola B - Analgésicos",
					Levels: []seedLevel{
						{
							Name: "Nivel 1 Superior",
							Items: []seedItem{
								{Barcode: "1111", SapCode: "2107262", Description: "ELEMENTAL CREM MANOS TE VERDE", Quantity: 2},
							},
						},
						{
							Name:  "Nivel 2 Medio",
							Items: []seedItem{},
						},
					},
				},
			},
		},
		{
			Name: "Pasillo 02 - Cuidado Personal",
			Gondolas: []seedGondola{
				{
					Name: "Góndola A - Cremas y Lociones",
					Levels: []seedLevel{
						{
							Name: "Nivel 1 Superior",
							Items: []seedItem{
								{Barcode: "1111", SapCode: "2107262", Description: "ELEMENTAL CREM MANOS TE VERDE", Quantity: 2},
							},
						},
						{
							Name: "Nivel 2 Medio",
							Items: []seedItem{
								{Barcode: "2222", SapCode: "2082146", Description: "COCA COLA REFRESCO ORIGINAL PE", Quantity: 1},
							},
						},
					},
				},
				{
					Name: "Góndola B - Higiene Diaria",
					Levels: []seedLevel{
						{
							Name: "Nivel 1 Superior",
							Items: []seedItem{
								{Barcode: "7591818215265", SapCode: "2080571", Description: "CLORACE TAB. 500MG-4MG X20", Quantity: 1},
							},
						},
					},
				},
			},
		},
		{
			Name: "Pasillo 03 - Bebidas y Snacks",
			Gondolas: []seedGondola{
				{
					Name: "Góndola A - Refrescos",
					Levels: []seedLevel{
						{
							Name: "Nivel 1 Superior",
							Items: []seedItem{
								{Barcode: "2222", SapCode: "2082146", Description: "COCA COLA REFRESCO ORIGINAL PE", Quantity: 4},
							},
						},
						{
							Name:  "Nivel 2 Inferior",
							Items: []seedItem{},
						},
					},
				},
			},
		},
	}

	existingAisles, err := repo.ListAisles(ctx)
	if err != nil {
		log.Fatalf("error listando pasillos: %v", err)
	}
	aisleByName := make(map[string]domain.Aisle, len(existingAisles))
	for _, a := range existingAisles {
		aisleByName[a.Name] = a
	}

	createdAisles := 0
	createdGondolas := 0
	createdLevels := 0
	createdItems := 0

	for aIdx, sa := range data {
		aisle, ok := aisleByName[sa.Name]
		if !ok {
			newAisle := &domain.Aisle{
				Name:      sa.Name,
				SortOrder: aIdx + 1,
				IsActive:  true,
			}
			if err := repo.CreateAisle(ctx, newAisle); err != nil {
				log.Fatalf("error creando pasillo %s: %v", sa.Name, err)
			}
			aisle = *newAisle
			createdAisles++
		}

		existingGondolas, err := repo.ListGondolasByAisle(ctx, aisle.ID)
		if err != nil {
			log.Fatalf("error listando góndolas: %v", err)
		}
		gondolaByName := make(map[string]domain.Gondola, len(existingGondolas))
		for _, g := range existingGondolas {
			gondolaByName[g.Name] = g
		}

		for gIdx, sg := range sa.Gondolas {
			gondola, ok := gondolaByName[sg.Name]
			if !ok {
				newGondola := &domain.Gondola{
					AisleID:   aisle.ID,
					Name:      sg.Name,
					SortOrder: gIdx + 1,
					IsActive:  true,
				}
				if err := repo.CreateGondola(ctx, newGondola); err != nil {
					log.Fatalf("error creando góndola %s: %v", sg.Name, err)
				}
				gondola = *newGondola
				createdGondolas++
			}

			existingLevels, err := repo.ListLevelsByGondola(ctx, gondola.ID)
			if err != nil {
				log.Fatalf("error listando niveles: %v", err)
			}
			levelByName := make(map[string]domain.Level, len(existingLevels))
			for _, l := range existingLevels {
				levelByName[l.Name] = l
			}

			for lIdx, sl := range sg.Levels {
				level, ok := levelByName[sl.Name]
				if !ok {
					newLevel := &domain.Level{
						GondolaID: gondola.ID,
						Name:      sl.Name,
						SortOrder: lIdx + 1,
						IsActive:  true,
					}
					if err := repo.CreateLevel(ctx, newLevel); err != nil {
						log.Fatalf("error creando nivel %s: %v", sl.Name, err)
					}
					level = *newLevel
					createdLevels++
				}

				if len(sl.Items) == 0 {
					continue
				}

				list, err := repo.GetOrCreateOpenListByLevel(ctx, level.ID, nil)
				if err != nil {
					log.Fatalf("error obteniendo lista abierta para %s: %v", sl.Name, err)
				}
				if len(list.Items) > 0 {
					continue
				}

				for iIdx, si := range sl.Items {
					bc := si.Barcode
					sap := si.SapCode
					item := &domain.LabelListItem{
						ListID:      list.ID,
						Barcode:     &bc,
						SapCode:     &sap,
						Description: si.Description,
						Quantity:    si.Quantity,
						SortOrder:   iIdx + 1,
					}
					if err := repo.AddItemToList(ctx, item); err != nil {
						log.Fatalf("error agregando ítem %s: %v", si.Description, err)
					}
					createdItems++
				}
			}
		}
	}

	fmt.Printf(
		"SEED OK -> pasillos=%d gondolas=%d niveles=%d items=%d\n",
		createdAisles,
		createdGondolas,
		createdLevels,
		createdItems,
	)
}
