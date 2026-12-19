package wpbridge

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// ProductItem is a normalized WooCommerce Store API product for the Zero-Node desktop phone preview.
type ProductItem struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Price        string   `json:"price"`
	RegularPrice string   `json:"regular_price,omitempty"`
	Category     string   `json:"category"`
	Image        string   `json:"image,omitempty"`
	Badge        string   `json:"badge,omitempty"`
	Rating       float64  `json:"rating"`
	InStock      bool     `json:"in_stock"`
	ShortDesc    string   `json:"short_desc"`
	Tags         []string `json:"tags,omitempty"`
}

// CategoryItem is a normalized category pill/card for commerce or editorial apps.
type CategoryItem struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Count int    `json:"count"`
	Icon  string `json:"icon"`
}

// PostItem is a normalized WordPress post/article item.
type PostItem struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Excerpt  string `json:"excerpt"`
	Category string `json:"category"`
	Date     string `json:"date"`
	Author   string `json:"author"`
	ReadTime string `json:"read_time"`
	Image    string `json:"image,omitempty"`
}

// PreviewData is the unified dataset rendered by the live phone canvas (either live WP or offline Demo).
type PreviewData struct {
	SiteName       string         `json:"site_name"`
	SiteURL        string         `json:"site_url"`
	Live           bool           `json:"live"`
	SourceLabel    string         `json:"source_label"`
	CurrencySymbol string         `json:"currency_symbol"`
	Products       []ProductItem  `json:"products"`
	Categories     []CategoryItem `json:"categories"`
	Posts          []PostItem     `json:"posts"`
	Notice         string         `json:"notice,omitempty"`
}

type wcStoreProduct struct {
	ID               int    `json:"id"`
	Name             string `json:"name"`
	ShortDescription string `json:"short_description"`
	Description      string `json:"description"`
	OnSale           bool   `json:"on_sale"`
	IsInStock        bool   `json:"is_in_stock"`
	AverageRating    string `json:"average_rating"`
	Prices           struct {
		Price             string `json:"price"`
		RegularPrice      string `json:"regular_price"`
		CurrencySymbol    string `json:"currency_symbol"`
		CurrencyMinorUnit int    `json:"currency_minor_unit"`
	} `json:"prices"`
	Images []struct {
		Src       string `json:"src"`
		Thumbnail string `json:"thumbnail"`
	} `json:"images"`
	Categories []struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"categories"`
}

type wcStoreCategory struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type wpPostRaw struct {
	ID    int    `json:"id"`
	Date  string `json:"date"`
	Title struct {
		Rendered string `json:"rendered"`
	} `json:"title"`
	Excerpt struct {
		Rendered string `json:"rendered"`
	} `json:"excerpt"`
	Embedded struct {
		Author []struct {
			Name string `json:"name"`
		} `json:"author"`
		FeaturedMedia []struct {
			SourceURL string `json:"source_url"`
		} `json:"wp:featuredmedia"`
		Terms [][]struct {
			Name string `json:"name"`
		} `json:"wp:term"`
	} `json:"_embedded"`
}

var htmlTagPattern = regexp.MustCompile(`<[^>]+>`)

func stripHTML(s string) string {
	cleaned := htmlTagPattern.ReplaceAllString(s, " ")
	cleaned = html.UnescapeString(cleaned)
	return strings.TrimSpace(strings.Join(strings.Fields(cleaned), " "))
}

func formatMinorPrice(raw string, symbol string, minor int) string {
	if raw == "" {
		return ""
	}
	if symbol == "" {
		symbol = "$"
	}
	symbol = html.UnescapeString(symbol)
	if minor <= 0 {
		return symbol + raw
	}
	val, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return symbol + raw
	}
	major := val / math.Pow10(minor)
	return fmt.Sprintf("%s%.2f", symbol, major)
}

// FetchPreviewData fetches live products, categories, and posts via WooCommerce Store API & WP REST API.
// Strictly uses public read endpoints (zero ck_/cs_ secrets).
func FetchPreviewData(ctx context.Context, rawURL string) (PreviewData, error) {
	norm, err := NormalizeSiteURL(rawURL)
	if err != nil {
		return PreviewData{}, err
	}

	client := newHTTPClient(norm, 10*time.Second)
	data := PreviewData{
		SiteName:       norm,
		SiteURL:        norm,
		Live:           true,
		SourceLabel:    "Live WordPress",
		CurrencySymbol: "$",
		Products:       []ProductItem{},
		Categories:     []CategoryItem{},
		Posts:          []PostItem{},
	}

	// Fetch site name from /wp-json/
	if body, ok := fetchJSONBytes(ctx, client, norm+"/wp-json/"); ok {
		var idx wpRootIndex
		if json.Unmarshal(body, &idx) == nil && strings.TrimSpace(idx.Name) != "" {
			data.SiteName = strings.TrimSpace(idx.Name)
		}
	}

	// Fetch WooCommerce Store API products
	if body, ok := fetchJSONBytes(ctx, client, norm+"/wp-json/wc/store/v1/products?per_page=12"); ok {
		var rawProds []wcStoreProduct
		if json.Unmarshal(body, &rawProds) == nil && len(rawProds) > 0 {
			data.SourceLabel = "Live WooCommerce Store API"
			for _, p := range rawProds {
				sym := html.UnescapeString(p.Prices.CurrencySymbol)
				if sym != "" {
					data.CurrencySymbol = sym
				}
				minor := p.Prices.CurrencyMinorUnit
				if minor == 0 && len(p.Prices.Price) >= 3 {
					minor = 2
				}
				cat := "Featured"
				if len(p.Categories) > 0 {
					cat = html.UnescapeString(p.Categories[0].Name)
				}
				img := ""
				if len(p.Images) > 0 {
					img = p.Images[0].Thumbnail
					if img == "" {
						img = p.Images[0].Src
					}
				}
				rating, _ := strconv.ParseFloat(p.AverageRating, 64)
				if rating == 0 {
					rating = 4.8
				}
				badge := ""
				if p.OnSale {
					badge = "Sale"
				}
				desc := stripHTML(p.ShortDescription)
				if desc == "" {
					desc = stripHTML(p.Description)
				}
				if len(desc) > 120 {
					desc = desc[:117] + "..."
				}
				data.Products = append(data.Products, ProductItem{
					ID:           strconv.Itoa(p.ID),
					Name:         html.UnescapeString(p.Name),
					Price:        formatMinorPrice(p.Prices.Price, sym, minor),
					RegularPrice: formatMinorPrice(p.Prices.RegularPrice, sym, minor),
					Category:     cat,
					Image:        img,
					Badge:        badge,
					Rating:       rating,
					InStock:      p.IsInStock,
					ShortDesc:    desc,
				})
			}
		}
	}

	// Fetch WooCommerce Store API categories
	if body, ok := fetchJSONBytes(ctx, client, norm+"/wp-json/wc/store/v1/products/categories?per_page=10"); ok {
		var rawCats []wcStoreCategory
		if json.Unmarshal(body, &rawCats) == nil {
			for _, c := range rawCats {
				if strings.EqualFold(c.Name, "Uncategorized") {
					continue
				}
				data.Categories = append(data.Categories, CategoryItem{
					ID:    strconv.Itoa(c.ID),
					Name:  html.UnescapeString(c.Name),
					Count: c.Count,
					Icon:  "tag",
				})
			}
		}
	}

	// Fall back to WordPress post categories (/wp-json/wp/v2/categories) for News, Blog & Service sites without WooCommerce.
	if len(data.Categories) == 0 {
		for _, catURL := range []string{
			norm + "/wp-json/wp/v2/categories?per_page=10&hide_empty=true",
			norm + "/wp-json/wp/v2/categories?per_page=10",
		} {
			if body, ok := fetchJSONBytes(ctx, client, catURL); ok {
				var wpCats []wcStoreCategory
				if json.Unmarshal(body, &wpCats) == nil && len(wpCats) > 0 {
					for _, c := range wpCats {
						if strings.EqualFold(c.Name, "Uncategorized") {
							continue
						}
						data.Categories = append(data.Categories, CategoryItem{
							ID:    strconv.Itoa(c.ID),
							Name:  html.UnescapeString(c.Name),
							Count: c.Count,
							Icon:  "folder",
						})
					}
					if len(data.Categories) > 0 {
						break
					}
				}
			}
		}
	}

	// Fetch WordPress posts with selective _embed (eliminates N+1 media/author/term calls)
	if body, ok := fetchJSONBytes(ctx, client, norm+"/wp-json/wp/v2/posts?per_page=8&_embed=wp:featuredmedia,author,wp:term"); ok {
		var rawPosts []wpPostRaw
		if json.Unmarshal(body, &rawPosts) == nil {
			for _, p := range rawPosts {
				author := "Editorial"
				if len(p.Embedded.Author) > 0 && p.Embedded.Author[0].Name != "" {
					author = p.Embedded.Author[0].Name
				}
				img := ""
				if len(p.Embedded.FeaturedMedia) > 0 {
					img = p.Embedded.FeaturedMedia[0].SourceURL
				}
				cat := "Stories"
				if len(p.Embedded.Terms) > 0 && len(p.Embedded.Terms[0]) > 0 {
					cat = html.UnescapeString(p.Embedded.Terms[0][0].Name)
				}
				dateStr := p.Date
				if len(dateStr) >= 10 {
					dateStr = dateStr[:10]
				}
				excerpt := stripHTML(p.Excerpt.Rendered)
				if len(excerpt) > 130 {
					excerpt = excerpt[:127] + "..."
				}
				data.Posts = append(data.Posts, PostItem{
					ID:       strconv.Itoa(p.ID),
					Title:    stripHTML(p.Title.Rendered),
					Excerpt:  excerpt,
					Category: cat,
					Date:     dateStr,
					Author:   author,
					ReadTime: "3 min read",
					Image:    img,
				})
			}
		}
	}

	if len(data.Products) == 0 && len(data.Posts) == 0 {
		fallback := SamplePreviewData("modern-shop")
		fallback.SiteName = data.SiteName
		fallback.SiteURL = norm
		fallback.Notice = "Connected to site, but no public products or posts were returned yet. Showing sample preview items."
		return fallback, nil
	}

	return data, nil
}

func fetchJSONBytes(ctx context.Context, client *http.Client, target string) ([]byte, bool) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, false
	}
	req.Header.Set("User-Agent", "SleekLocal-Press2App/0.1")
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, false
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, false
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	if err != nil {
		return nil, false
	}
	return b, true
}

// SamplePreviewData returns rich, 100% offline preview data tailored to each Starter Kit.
func SamplePreviewData(starterKit string) PreviewData {
	switch starterKit {
	case "boutique-fashion":
		return PreviewData{
			SiteName:       "Atelier Nord",
			SiteURL:        "offline://sample-boutique",
			Live:           false,
			SourceLabel:    "Offline Sample Boutique",
			CurrencySymbol: "$",
			Categories: []CategoryItem{
				{ID: "new", Name: "New In", Count: 24, Icon: "sparkles"},
				{ID: "outerwear", Name: "Outerwear", Count: 18, Icon: "layers"},
				{ID: "knitwear", Name: "Knitwear", Count: 14, Icon: "feather"},
				{ID: "accessories", Name: "Bags", Count: 11, Icon: "shopping-bag"},
			},
			Products: []ProductItem{
				{ID: "f1", Name: "Structured Linen Trench", Price: "$168.00", RegularPrice: "$210.00", Category: "Outerwear", Badge: "20% Off", Rating: 4.9, InStock: true, ShortDesc: "Breathable Belgian linen tailored for crisp transitional weather."},
				{ID: "f2", Name: "Merino Ribbed Crewneck", Price: "$94.00", Category: "Knitwear", Badge: "Bestseller", Rating: 4.8, InStock: true, ShortDesc: "Ultra-fine combed merino wool knit with subtle cuff ribbing."},
				{ID: "f3", Name: "Pebbled Leather Tote", Price: "$142.00", Category: "Bags", Rating: 4.9, InStock: true, ShortDesc: "Fits a 14-inch laptop with magnetic closure and suede interior."},
				{ID: "f4", Name: "Wide-Leg Cotton Trouser", Price: "$86.00", Category: "New In", Badge: "New", Rating: 4.7, InStock: true, ShortDesc: "High-waisted organic cotton twill with effortless drape."},
			},
			Posts: []PostItem{
				{ID: "fp1", Title: "Autumn Capsule Wardrobe: 7 Essential Layers", Excerpt: "How to mix warm neutrals and structured linen for effortless daily outfits.", Category: "Lookbook", Date: "2026-12-10", Author: "Clara Jensen", ReadTime: "4 min read"},
				{ID: "fp2", Title: "Caring for Natural Merino & Linen Fabrics", Excerpt: "Simple cold-wash rituals that keep bespoke garments looking new for years.", Category: "Care Guide", Date: "2026-12-04", Author: "Studio Team", ReadTime: "3 min read"},
			},
		}
	case "grocery-quick-add":
		return PreviewData{
			SiteName:       "FreshCart Local",
			SiteURL:        "offline://sample-grocery",
			Live:           false,
			SourceLabel:    "Offline Sample Market",
			CurrencySymbol: "$",
			Categories: []CategoryItem{
				{ID: "produce", Name: "Produce", Count: 42, Icon: "leaf"},
				{ID: "bakery", Name: "Bakery", Count: 19, Icon: "sun"},
				{ID: "dairy", Name: "Dairy", Count: 28, Icon: "droplet"},
				{ID: "pantry", Name: "Pantry", Count: 56, Icon: "package"},
			},
			Products: []ProductItem{
				{ID: "g1", Name: "Organic Hass Avocados (3pk)", Price: "$4.99", RegularPrice: "$5.99", Category: "Produce", Badge: "Fresh", Rating: 4.9, InStock: true, ShortDesc: "Hand-picked ripe organic avocados delivered in 25 mins."},
				{ID: "g2", Name: "Sourdough Country Loaf", Price: "$6.50", Category: "Bakery", Badge: "Warm", Rating: 4.9, InStock: true, ShortDesc: "Stone-baked 24-hour fermented artisan sourdough."},
				{ID: "g3", Name: "Pasture-Raised Eggs (12ct)", Price: "$7.20", Category: "Dairy", Rating: 4.8, InStock: true, ShortDesc: "Rich golden yolks from local family farms."},
				{ID: "g4", Name: "Cold-Pressed Olive Oil 500ml", Price: "$14.50", Category: "Pantry", Badge: "Top Pick", Rating: 4.9, InStock: true, ShortDesc: "Single-origin early harvest extra virgin olive oil."},
			},
			Posts: []PostItem{
				{ID: "gp1", Title: "15-Minute Mediterranean Grain Bowls", Excerpt: "Turn crisp seasonal produce into bright weekday lunches.", Category: "Recipes", Date: "2026-12-12", Author: "Chef Maya", ReadTime: "2 min read"},
			},
		}
	case "news-magazine":
		return PreviewData{
			SiteName:       "Signal Daily",
			SiteURL:        "offline://sample-magazine",
			Live:           false,
			SourceLabel:    "Offline Sample Magazine",
			CurrencySymbol: "$",
			Categories: []CategoryItem{
				{ID: "tech", Name: "Tech", Count: 31, Icon: "cpu"},
				{ID: "design", Name: "Design", Count: 22, Icon: "compass"},
				{ID: "business", Name: "Business", Count: 17, Icon: "briefcase"},
				{ID: "guides", Name: "Guides", Count: 14, Icon: "book-open"},
			},
			Products: []ProductItem{
				{ID: "n1", Name: "Annual Digital Membership", Price: "$29.00", Category: "Membership", Badge: "Ad-Free", Rating: 4.9, InStock: true, ShortDesc: "Offline reading, audio briefings, and weekend long-reads."},
			},
			Posts: []PostItem{
				{ID: "np1", Title: "Why Independent Publishers Are Launching Native Mobile Apps", Excerpt: "Direct reader relationships and instant offline caching beat algorithm feeds every time.", Category: "Tech", Date: "2026-12-16", Author: "Hannah Brooks", ReadTime: "5 min read"},
				{ID: "np2", Title: "Inside Calm Interface Design for Small Screens", Excerpt: "Less chrome, sharper typography, and thumb-first navigation lift retention by 40%.", Category: "Design", Date: "2026-12-14", Author: "David Lin", ReadTime: "4 min read"},
				{ID: "np3", Title: "How Local Stores Turn WordPress Content Into Repeat Visits", Excerpt: "Pairing fast native reading with subtle push alerts keeps communities engaged.", Category: "Business", Date: "2026-12-11", Author: "Amira Patel", ReadTime: "6 min read"},
			},
		}
	case "business-services":
		return PreviewData{
			SiteName:       "Harbor Studio",
			SiteURL:        "offline://sample-services",
			Live:           false,
			SourceLabel:    "Offline Sample Business",
			CurrencySymbol: "$",
			Categories: []CategoryItem{
				{ID: "consulting", Name: "Strategy", Count: 6, Icon: "compass"},
				{ID: "design", Name: "Design", Count: 8, Icon: "sparkles"},
				{ID: "care", Name: "Care Plans", Count: 4, Icon: "shield"},
			},
			Products: []ProductItem{
				{ID: "b1", Name: "Brand & Mobile UX Sprint", Price: "$490.00", Category: "Design", Badge: "Popular", Rating: 5.0, InStock: true, ShortDesc: "5-day focused sprint covering visual language and native prototypes."},
				{ID: "b2", Name: "Site Speed & API Audit", Price: "$190.00", Category: "Strategy", Rating: 4.9, InStock: true, ShortDesc: "Deep technical review of caching, REST latency, and mobile readiness."},
			},
			Posts: []PostItem{
				{ID: "bp1", Title: "Case Study: Cutting Mobile Checkout Time in Half", Excerpt: "How a local specialty retailer boosted mobile conversion with native navigation.", Category: "Case Study", Date: "2026-12-09", Author: "Harbor Team", ReadTime: "4 min read"},
			},
		}
	default:
		return PreviewData{
			SiteName:       "Nordic Goods",
			SiteURL:        "offline://sample-store",
			Live:           false,
			SourceLabel:    "Offline Sample Store",
			CurrencySymbol: "$",
			Categories: []CategoryItem{
				{ID: "desk", Name: "Desk", Count: 18, Icon: "monitor"},
				{ID: "audio", Name: "Audio", Count: 12, Icon: "headphones"},
				{ID: "carry", Name: "Carry", Count: 15, Icon: "briefcase"},
				{ID: "home", Name: "Home", Count: 21, Icon: "home"},
			},
			Products: []ProductItem{
				{ID: "p1", Name: "Aero Mechanical Keyboard", Price: "$129.00", RegularPrice: "$159.00", Category: "Desk", Badge: "20% Off", Rating: 4.9, InStock: true, ShortDesc: "CNC aluminum compact keyboard with hot-swap tactile switches."},
				{ID: "p2", Name: "Studio Monitor Headphones", Price: "$189.00", Category: "Audio", Badge: "Bestseller", Rating: 4.8, InStock: true, ShortDesc: "Neutral acoustic tuning with 42-hour battery and plush earcups."},
				{ID: "p3", Name: "Minimal Ceramic Pour-Over", Price: "$44.00", Category: "Home", Badge: "New", Rating: 4.9, InStock: true, ShortDesc: "Matte stoneware dripper crafted for crisp morning brews."},
				{ID: "p4", Name: "Weatherproof Tech Sling", Price: "$78.00", Category: "Carry", Rating: 4.7, InStock: true, ShortDesc: "Recycled ripstop shell with magnetic quick-release buckle."},
			},
			Posts: []PostItem{
				{ID: "mp1", Title: "Designing a Distraction-Free Desk Setup", Excerpt: "Three tactile upgrades that turn any small corner into a calm workspace.", Category: "Journal", Date: "2026-12-15", Author: "Nordic Editorial", ReadTime: "3 min read"},
				{ID: "mp2", Title: "Behind the Materials: Recycled Ripstop & Stoneware", Excerpt: "Why we choose repairable, durable materials for everyday carry goods.", Category: "Craft", Date: "2026-12-08", Author: "Nordic Editorial", ReadTime: "4 min read"},
			},
		}
	}
}
