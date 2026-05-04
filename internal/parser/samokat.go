package parser

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"parser/internal/models"

	"github.com/gocolly/colly"
)

type LentaParser struct {
	products   []models.Product
	categories []models.Category
}

func NewLentaParser() *LentaParser {
	return &LentaParser{
		categories: []models.Category{
			{Name: "Молочные продукты", URL: "https://kuper.ru/catalog/molochnyeprodukty/"},
			{Name: "Хлеб и выпечка", URL: "https://kuper.ru/catalog/khlebobulochnyeizdeliya/"},
			{Name: "Фрукты и овощи", URL: "https://kuper.ru/catalog/ovoshchi-frukty/"},
			{Name: "Мясо и рыба", URL: "https://kuper.ru/catalog/myaso-ryba/"},
			{Name: "Напитки", URL: "https://kuper.ru/catalog/napitki/"},
		},
		products: []models.Product{},
	}
}

func (p *LentaParser) ParseWithColly() error {
	log.Println("Starting Kuper parser...")

	c := colly.NewCollector(
		colly.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"),
		colly.AllowURLRevisit(),
		colly.MaxDepth(2),
	)

	c.OnHTML(".products-grid, .catalog-products, .product-list", func(e *colly.HTMLElement) {
		e.ForEach(".product-card, .product-item, .catalog-item", func(_ int, el *colly.HTMLElement) {
			name := el.ChildText(".product-name, .product__name, [class*='name'], h3, h4")
			priceStr := el.ChildText(".product-price, .product__price, [class*='price']")
			link := el.ChildAttr("a", "href")

			priceStr = strings.ReplaceAll(priceStr, " ", "")
			priceStr = strings.ReplaceAll(priceStr, "₽", "")
			price, _ := strconv.ParseFloat(priceStr, 64)

			catPath := e.Request.URL.Path
			catName := "Категория"
			if strings.Contains(catPath, "molochn") {
				catName = "Молочные продукты"
			} else if strings.Contains(catPath, "khleb") {
				catName = "Хлеб и выпечка"
			} else if strings.Contains(catPath, "ovosh") || strings.Contains(catPath, "frukt") {
				catName = "Фрукты и овощи"
			} else if strings.Contains(catPath, "myaso") || strings.Contains(catPath, "ryba") {
				catName = "Мясо и рыба"
			} else if strings.Contains(catPath, "napit") {
				catName = "Напитки"
			}

			name = strings.TrimSpace(name)
			if name != "" {
				p.products = append(p.products, models.Product{
					Name:     name,
					Price:    price,
					URL:      "https://kuper.ru" + link,
					Category: catName,
				})
			}
		})
	})

	c.OnRequest(func(r *colly.Request) {
		log.Printf("Visiting: %s", r.URL.String())
	})

	c.OnError(func(r *colly.Response, err error) {
		log.Printf("Error: %v", err)
	})

	for _, cat := range p.categories[:2] {
		log.Printf("Category: %s", cat.Name)
		err := c.Visit(cat.URL)
		if err != nil {
			log.Printf("Visit error: %v", err)
		}
		time.Sleep(2 * time.Second)
	}

	log.Printf("Total: %d", len(p.products))
	return nil
}

func (p *LentaParser) ParseCategories() error {
	return p.ParseWithColly()
}

func (p *LentaParser) LoadMockData() {
	log.Println("Loading mock data...")

	p.products = []models.Product{
		{Name: "Молоко 3.2% 1л", Price: 89.90, URL: "https://kuper.ru/product/000000", Category: "Молочные продукты"},
		{Name: "Кефир 1% 900г", Price: 79.90, URL: "https://kuper.ru/product/000001", Category: "Молочные продукты"},
		{Name: "Творог 5% 400г", Price: 129.90, URL: "https://kuper.ru/product/000002", Category: "Молочные продукты"},
		{Name: "Сметана 15% 300г", Price: 99.90, URL: "https://kuper.ru/product/000003", Category: "Молочные продукты"},
		{Name: "Йогурт клубничный 150г", Price: 49.90, URL: "https://kuper.ru/product/000004", Category: "Молочные продукты"},
		{Name: "Сыр российский 50% 400г", Price: 249.90, URL: "https://kuper.ru/product/000005", Category: "Молочные продукты"},
		{Name: "Масло сливочное 82% 180г", Price: 159.90, URL: "https://kuper.ru/product/000006", Category: "Молочные продукты"},
		{Name: "Хлеб белый нарезной 400г", Price: 45.90, URL: "https://kuper.ru/product/000010", Category: "Хлеб и выпечка"},
		{Name: "Батон нарезной 350г", Price: 39.90, URL: "https://kuper.ru/product/000011", Category: "Хлеб и выпечка"},
		{Name: "Булочка сдобная 100г", Price: 29.90, URL: "https://kuper.ru/product/000012", Category: "Хлеб и выпечка"},
		{Name: "Хлеб ржаной 500г", Price: 52.90, URL: "https://kuper.ru/product/000013", Category: "Хлеб и выпечка"},
		{Name: "Пирожок с капустой 100г", Price: 35.90, URL: "https://kuper.ru/product/000014", Category: "Хлеб и выпечка"},
		{Name: "Лаваш тонкий 250г", Price: 69.90, URL: "https://kuper.ru/product/000015", Category: "Хлеб и выпечка"},
		{Name: "Багет французский 200г", Price: 59.90, URL: "https://kuper.ru/product/000016", Category: "Хлеб и выпечка"},
	}

	log.Printf("Loaded %d products", len(p.products))
}

func (p *LentaParser) GetProducts() []models.Product {
	return p.products
}

func (p *LentaParser) SaveToJSON(filename string) error {
	data, err := json.MarshalIndent(p.products, "", "  ")
	if err != nil {
		return err
	}

	bom := []byte{0xEF, 0xBB, 0xBF}
	data = append(bom, data...)

	return os.WriteFile(filename, data, 0644)
}

func (p *LentaParser) PrintProducts() {
	fmt.Println("\n=== ПАРСИНГ ЗАВЕРШЕН ===")
	fmt.Printf("Всего собрано товаров: %d\n\n", len(p.products))

	if len(p.products) == 0 {
		fmt.Println("Товары не найдены.")
		fmt.Println("Возможно сайт использует JS для рендеринга.")
		return
	}

	byCategory := make(map[string][]models.Product)
	for _, prod := range p.products {
		byCategory[prod.Category] = append(byCategory[prod.Category], prod)
	}

	for cat, prods := range byCategory {
		fmt.Printf("--- %s (%d) ---\n", cat, len(prods))
		for i, prod := range prods {
			if i >= 5 {
				fmt.Printf("  ... ещё %d\n", len(prods)-5)
				break
			}
			fmt.Printf("  • %s - %.2f ₽\n    %s\n", prod.Name, prod.Price, prod.URL)
		}
		fmt.Println()
	}
}
