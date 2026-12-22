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
	MediaCount     int            `json:"media_count,omitempty"`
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
		CurrencyMinorUnit *int   `json:"currency_minor_unit"`
		CurrencyPrefix    string `json:"currency_prefix"`
		CurrencySuffix    string `json:"currency_suffix"`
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
			SourceURL    string `json:"source_url"`
			MediaDetails struct {
				Sizes map[string]struct {
					SourceURL string `json:"source_url"`
				} `json:"sizes"`
			} `json:"media_details"`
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

func formatMinorPriceWithAffix(raw string, symbol string, minor int, prefix string, suffix string) string {
	if raw == "" {
		return ""
	}
	if symbol == "" {
		symbol = "$"
	}
	symbol = html.UnescapeString(symbol)
	if minor < 0 {
		minor = 0
	} else if minor > 6 {
		minor = 6
	}
	var amount string
	if minor == 0 {
		amount = raw
	} else {
		val, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			amount = raw
		} else {
			major := val / math.Pow10(minor)
			amount = fmt.Sprintf("%.*f", minor, major)
		}
	}
	if prefix != "" || suffix != "" {
		return html.UnescapeString(prefix) + amount + html.UnescapeString(suffix)
	}
	return symbol + amount
}

func formatMinorPrice(raw string, symbol string, minor int) string {
	return formatMinorPriceWithAffix(raw, symbol, minor, "", "")
}

// FetchPreviewData fetches live products, categories, and posts via WooCommerce Store API & WP REST API.
// Strictly uses public read endpoints (zero ck_/cs_ secrets).
func FetchPreviewData(ctx context.Context, rawURL string, starterKit ...string) (PreviewData, error) {
	fallbackKit := "modern-shop"
	if len(starterKit) > 0 && strings.TrimSpace(starterKit[0]) != "" {
		fallbackKit = strings.TrimSpace(starterKit[0])
	}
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

	// Fetch site name from /wp-json/ — fail fast if the host itself is unreachable
	// instead of spending 12-15s sequentially timing out 6 more endpoints.
	if body, ok, transportErr := fetchJSONBytesWithTransport(ctx, client, norm+"/wp-json/"); ok {
		var idx wpRootIndex
		if json.Unmarshal(body, &idx) == nil && strings.TrimSpace(idx.Name) != "" {
			data.SiteName = strings.TrimSpace(idx.Name)
		}
	} else if transportErr {
		fallback := SamplePreviewData(fallbackKit)
		fallback.SiteName = data.SiteName
		fallback.SiteURL = norm
		fallback.Notice = "Site is currently offline or unreachable. Showing sample preview items until your WordPress site is running."
		return fallback, nil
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
				minor := 2
				if p.Prices.CurrencyMinorUnit != nil {
					minor = *p.Prices.CurrencyMinorUnit
					if minor < 0 {
						minor = 0
					} else if minor > 6 {
						minor = 6
					}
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
				desc = truncateRunesWithEllipsis(desc, 120)
				data.Products = append(data.Products, ProductItem{
					ID:           strconv.Itoa(p.ID),
					Name:         html.UnescapeString(p.Name),
					Price:        formatMinorPriceWithAffix(p.Prices.Price, sym, minor, p.Prices.CurrencyPrefix, p.Prices.CurrencySuffix),
					RegularPrice: formatMinorPriceWithAffix(p.Prices.RegularPrice, sym, minor, p.Prices.CurrencyPrefix, p.Prices.CurrencySuffix),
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
					fm := p.Embedded.FeaturedMedia[0]
					for _, sizeKey := range []string{"medium", "medium_large", "large"} {
						if sz, ok := fm.MediaDetails.Sizes[sizeKey]; ok && sz.SourceURL != "" {
							img = sz.SourceURL
							break
						}
					}
					if img == "" {
						img = fm.SourceURL
					}
				}
				cat := "Stories"
				if len(p.Embedded.Terms) > 0 && len(p.Embedded.Terms[0]) > 0 {
					cat = html.UnescapeString(p.Embedded.Terms[0][0].Name)
				}
				dateStr := p.Date
				if rs := []rune(dateStr); len(rs) >= 10 {
					dateStr = string(rs[:10])
				}
				excerpt := truncateRunesWithEllipsis(stripHTML(p.Excerpt.Rendered), 130)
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

	if n, ok := probeEndpointTotal(ctx, client, norm+"/wp-json/wp/v2/media?per_page=1&media_type=image"); ok {
		data.MediaCount = n
	}

	if len(data.Products) == 0 && len(data.Posts) == 0 {
		fallback := SamplePreviewData(fallbackKit)
		fallback.SiteName = data.SiteName
		fallback.SiteURL = norm
		fallback.MediaCount = data.MediaCount
		fallback.Notice = "Connected to site, but no public products or posts were returned yet. Showing sample preview items."
		return fallback, nil
	}

	return data, nil
}

func fetchJSONBytes(ctx context.Context, client *http.Client, target string) ([]byte, bool) {
	body, ok, _ := fetchJSONBytesWithTransport(ctx, client, target)
	return body, ok
}

func fetchJSONBytesWithTransport(ctx context.Context, client *http.Client, target string) ([]byte, bool, bool) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, false, false
	}
	req.Header.Set("User-Agent", "SleekLocal-Press2App/0.1")
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, false, true
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, false, false
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	if err != nil {
		return nil, false, false
	}
	return b, true, false
}

// SamplePreviewData returns rich, 100% offline preview data tailored to each Starter Kit.
func SamplePreviewData(starterKit string) PreviewData {
	if extra, ok := samplePreviewExtra(starterKit); ok {
		return extra
	}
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
				{ID: "f5", Name: "Nordic Crossbody Sling", Price: "$96.00", RegularPrice: "$118.00", Category: "Bags", Badge: "Sale", Rating: 4.8, InStock: true, ShortDesc: "Vegetable-tanned everyday leather sling with brass hardware."},
				{ID: "f6", Name: "Cashmere Studio Scarf", Price: "$72.00", Category: "Knitwear", Badge: "Limited", Rating: 4.9, InStock: true, ShortDesc: "Brushed Mongolian cashmere woven in warm oatmeal."},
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
				{ID: "g5", Name: "Single-Origin Pour-Over Beans", Price: "$16.00", Category: "Pantry", Badge: "Roasted", Rating: 4.9, InStock: true, ShortDesc: "Small-batch washed Colombian beans roasted weekly."},
				{ID: "g6", Name: "Heirloom Cherry Tomatoes", Price: "$5.40", Category: "Produce", Badge: "Local", Rating: 4.8, InStock: true, ShortDesc: "Vine-ripened medley picked this morning."},
			},
			Posts: []PostItem{
				{ID: "gp1", Title: "15-Minute Mediterranean Grain Bowls", Excerpt: "Turn crisp seasonal produce into bright weekday lunches.", Category: "Recipes", Date: "2026-12-12", Author: "Chef Maya", ReadTime: "2 min read"},
			},
		}
	case "news-magazine":
		return PreviewData{
			SiteName:       "Pulse Daily",
			SiteURL:        "offline://sample-magazine",
			Live:           false,
			SourceLabel:    "Sample Preview",
			CurrencySymbol: "$",
			Categories: []CategoryItem{
				{ID: "tech", Name: "Tech", Count: 31, Icon: "cpu"},
				{ID: "design", Name: "Design", Count: 22, Icon: "compass"},
				{ID: "business", Name: "Business", Count: 17, Icon: "briefcase"},
				{ID: "world", Name: "World", Count: 19, Icon: "globe"},
			},
			Products: []ProductItem{},
			Posts: []PostItem{
				{ID: "np1", Title: "Why Independent Publishers Are Launching Native Mobile Apps", Excerpt: "Direct reader relationships and instant offline caching beat algorithm feeds every time.", Category: "Tech", Date: "2026-12-16", Author: "Hannah Brooks", ReadTime: "5 min read"},
				{ID: "np2", Title: "Inside Calm Interface Design for Small Screens", Excerpt: "Less chrome, sharper typography, and thumb-first navigation lift retention by 40%.", Category: "Design", Date: "2026-12-14", Author: "David Lin", ReadTime: "4 min read"},
				{ID: "np3", Title: "How Local Brands Turn WordPress Content Into Repeat Visits", Excerpt: "Pairing fast native reading with subtle push alerts keeps communities engaged.", Category: "Business", Date: "2026-12-11", Author: "Amira Patel", ReadTime: "6 min read"},
				{ID: "np4", Title: "Solar Microgrids Hit Record Adoption Across Coastal Cities", Excerpt: "New neighborhood battery collectives cut peak power bills by a third this winter.", Category: "World", Date: "2026-12-09", Author: "Lucas Meyer", ReadTime: "5 min read"},
			},
		}
	case "business-services":
		return PreviewData{
			SiteName:       "Apex Care & Studio",
			SiteURL:        "offline://sample-services",
			Live:           false,
			SourceLabel:    "Sample Preview",
			CurrencySymbol: "$",
			Categories: []CategoryItem{
				{ID: "consulting", Name: "Advisory", Count: 6, Icon: "compass"},
				{ID: "wellness", Name: "Care Plans", Count: 8, Icon: "sparkles"},
				{ID: "bookings", Name: "Appointments", Count: 4, Icon: "shield"},
			},
			Products: []ProductItem{},
			Posts: []PostItem{
				{ID: "bp1", Title: "Client Story: Cutting Appointment Booking Time in Half", Excerpt: "How a multi-location clinic simplified mobile scheduling and patient follow-ups.", Category: "Case Study", Date: "2026-12-09", Author: "Apex Team", ReadTime: "4 min read"},
				{ID: "bp2", Title: "2026 Preventive Wellness & Studio Care Guide", Excerpt: "Simple seasonal checklists our specialists share with every returning client.", Category: "Guide", Date: "2026-12-04", Author: "Dr. Elena Vance", ReadTime: "3 min read"},
			},
		}
	case "restaurant-cafe":
		return PreviewData{
			SiteName:       "Saffron & Mint",
			SiteURL:        "offline://sample-restaurant",
			Live:           false,
			SourceLabel:    "Sample Preview",
			CurrencySymbol: "$",
			Categories: []CategoryItem{
				{ID: "pizza", Name: "Wood-Fired", Count: 14, Icon: "flame"},
				{ID: "bowls", Name: "Fresh Bowls", Count: 11, Icon: "leaf"},
				{ID: "coffee", Name: "Espresso Bar", Count: 16, Icon: "coffee"},
				{ID: "desserts", Name: "Bakery", Count: 9, Icon: "sparkles"},
			},
			Products: []ProductItem{
				{ID: "r1", Name: "Wood-Fired Margherita Pizza", Price: "$16.50", RegularPrice: "$19.00", Category: "Wood-Fired", Badge: "Chef Pick", Rating: 4.9, InStock: true, ShortDesc: "San Marzano tomatoes, fior di latte mozzarella, and sweet basil."},
				{ID: "r2", Name: "Iced Citrus Espresso Tonic", Price: "$5.75", Category: "Espresso Bar", Badge: "Popular", Rating: 4.8, InStock: true, ShortDesc: "Double-shot single-origin espresso layered over blood-orange tonic."},
				{ID: "r3", Name: "Burrata & Heirloom Bowl", Price: "$14.00", Category: "Fresh Bowls", Badge: "Fresh", Rating: 4.9, InStock: true, ShortDesc: "Creamy burrata, charred sourdough croutons, basil oil & arugula."},
				{ID: "r4", Name: "Artisan Pour-Over Reserve", Price: "$6.25", Category: "Espresso Bar", Rating: 4.8, InStock: true, ShortDesc: "Washed Ethiopian roast brewed fresh to order."},
				{ID: "r5", Name: "Sourdough Garlic Flatbread", Price: "$9.50", Category: "Bakery", Badge: "Warm", Rating: 4.7, InStock: true, ShortDesc: "48-hour fermented crust brushed with rosemary olive oil."},
				{ID: "r6", Name: "Truffle Mushroom Pizza", Price: "$18.50", Category: "Wood-Fired", Rating: 4.9, InStock: true, ShortDesc: "Roasted cremini, thyme ricotta, and aged parmesan."},
			},
			Posts: []PostItem{
				{ID: "rp1", Title: "Winter Harvest Menu: Local Farms Behind Every Dish", Excerpt: "Meet the three family growers supplying our wood-fired kitchen this season.", Category: "Kitchen Notes", Date: "2026-12-12", Author: "Chef Marco", ReadTime: "3 min read"},
			},
		}
	case "directory-listings":
		return PreviewData{
			SiteName:       "Skyline Realty",
			SiteURL:        "offline://sample-realestate",
			Live:           false,
			SourceLabel:    "Sample Preview",
			CurrencySymbol: "$",
			Categories: []CategoryItem{
				{ID: "buy", Name: "Buy", Count: 48, Icon: "home"},
				{ID: "rent", Name: "Rent", Count: 32, Icon: "key"},
				{ID: "new", Name: "New Builds", Count: 16, Icon: "sparkles"},
				{ID: "commercial", Name: "Commercial", Count: 12, Icon: "building"},
			},
			Products: []ProductItem{},
			Posts: []PostItem{
				{ID: "dl1", Title: "Cedar Ridge Modern Villa · $485,000", Excerpt: "3 Bd · 2 Ba · 1,840 sqft · Sunlit pool terrace, cedar soffits & chef kitchen in South Austin.", Category: "Buy", Date: "2026-12-16", Author: "Maya Torres", ReadTime: "Tour Ready"},
				{ID: "dl2", Title: "Skyline Glass Penthouse · $690,000", Excerpt: "2 Bd · 2.5 Ba · 1,520 sqft · Panoramic downtown terrace, EV parking & concierge lobby.", Category: "New Builds", Date: "2026-12-14", Author: "Jordan Park", ReadTime: "Open Sat"},
				{ID: "dl3", Title: "Riverside Garden Loft · $2,650/mo", Excerpt: "2 Bd · 2 Ba · 1,180 sqft · Private courtyard, walk to coffee shops & trail access.", Category: "Rent", Date: "2026-12-11", Author: "Maya Torres", ReadTime: "Available Now"},
			},
		}
	case "courses-lms":
		return PreviewData{
			SiteName:       "SkillSpark Academy",
			SiteURL:        "offline://sample-courses",
			Live:           false,
			SourceLabel:    "Sample Preview",
			CurrencySymbol: "$",
			Categories: []CategoryItem{
				{ID: "design", Name: "UI Design", Count: 18, Icon: "sparkles"},
				{ID: "wordpress", Name: "WordPress", Count: 24, Icon: "layers"},
				{ID: "mobile", Name: "Mobile Apps", Count: 14, Icon: "smartphone"},
				{ID: "growth", Name: "Launch", Count: 9, Icon: "rocket"},
			},
			Products: []ProductItem{},
			Posts: []PostItem{
				{ID: "cl1", Title: "Module 4: Designing Calm Native Mobile Screens", Excerpt: "18 min · Learn visual hierarchy, WCAG contrast, and thumb-first navigation patterns.", Category: "UI Design", Date: "2026-12-16", Author: "Nadia Chen", ReadTime: "18 min"},
				{ID: "cl2", Title: "Module 5: Connecting WordPress REST APIs Cleanly", Excerpt: "22 min · Stream live posts, custom fields, and media with instant offline caching.", Category: "WordPress", Date: "2026-12-13", Author: "Samir Rao", ReadTime: "22 min"},
				{ID: "cl3", Title: "Module 6: Shipping to App Store & Google Play", Excerpt: "15 min · Step-by-step icons, privacy manifests, and smooth review approval.", Category: "Launch", Date: "2026-12-10", Author: "Nadia Chen", ReadTime: "15 min"},
			},
		}
	case "podcast-audio":
		return PreviewData{
			SiteName:       "WaveCast Studio",
			SiteURL:        "offline://sample-podcast",
			Live:           false,
			SourceLabel:    "Sample Preview",
			CurrencySymbol: "$",
			Categories: []CategoryItem{
				{ID: "s4", Name: "Season 4", Count: 16, Icon: "mic"},
				{ID: "interviews", Name: "Interviews", Count: 28, Icon: "users"},
				{ID: "deepdives", Name: "Deep Dives", Count: 14, Icon: "compass"},
				{ID: "qa", Name: "Listener Q&A", Count: 10, Icon: "message"},
			},
			Products: []ProductItem{},
			Posts: []PostItem{
				{ID: "pa1", Title: "Ep. 48 — Building Calm, Fast Software in 2026", Excerpt: "42 min · Why lightweight desktop & mobile tools beat bloated cloud suites.", Category: "Season 4", Date: "2026-12-16", Author: "Alex & Priya", ReadTime: "42 min"},
				{ID: "pa2", Title: "Ep. 47 — Independent Creators Owning Their Mobile Audience", Excerpt: "36 min · Turning WordPress sites into direct-to-listener apps with zero algorithm tax.", Category: "Interviews", Date: "2026-12-10", Author: "Alex & Priya", ReadTime: "36 min"},
				{ID: "pa3", Title: "Ep. 46 — Audio Storytelling & Offline Listening Craft", Excerpt: "29 min · Show notes, chapters, and crystal-clear studio vocal chains.", Category: "Deep Dives", Date: "2026-12-03", Author: "Alex & Priya", ReadTime: "29 min"},
			},
		}
	default:
		return PreviewData{
			SiteName:       "ShopNova",
			SiteURL:        "offline://sample-store",
			Live:           false,
			SourceLabel:    "Sample Preview",
			CurrencySymbol: "$",
			Categories: []CategoryItem{
				{ID: "footwear", Name: "Footwear", Count: 18, Icon: "sparkles"},
				{ID: "watches", Name: "Watches", Count: 14, Icon: "clock"},
				{ID: "audio", Name: "Audio", Count: 12, Icon: "headphones"},
				{ID: "desk", Name: "Desk", Count: 16, Icon: "monitor"},
				{ID: "carry", Name: "Carry", Count: 15, Icon: "briefcase"},
			},
			Products: []ProductItem{
				{ID: "p5", Name: "AeroPulse Runner Sneakers", Price: "$89.00", RegularPrice: "$129.00", Category: "Footwear", Badge: "31% Off", Rating: 4.9, InStock: true, ShortDesc: "Featherweight mesh runners with responsive cobalt-coral cushioning."},
				{ID: "p6", Name: "NovaWatch Titanium Ultra", Price: "$219.00", RegularPrice: "$269.00", Category: "Watches", Badge: "19% Off", Rating: 4.9, InStock: true, ShortDesc: "Sapphire OLED display, 10-day battery, and dual-band GPS tracking."},
				{ID: "p2", Name: "Studio Monitor Headphones", Price: "$189.00", RegularPrice: "$229.00", Category: "Audio", Badge: "Bestseller", Rating: 4.8, InStock: true, ShortDesc: "Neutral acoustic tuning with 42-hour battery and plush earcups."},
				{ID: "p1", Name: "Aero Mechanical Keyboard", Price: "$129.00", RegularPrice: "$159.00", Category: "Desk", Badge: "20% Off", Rating: 4.9, InStock: true, ShortDesc: "CNC aluminum compact keyboard with hot-swap tactile switches."},
				{ID: "p4", Name: "Weatherproof Tech Sling", Price: "$78.00", RegularPrice: "$94.00", Category: "Carry", Badge: "Popular", Rating: 4.7, InStock: true, ShortDesc: "Recycled ripstop shell with magnetic quick-release buckle."},
				{ID: "p3", Name: "Minimal Ceramic Pour-Over", Price: "$44.00", Category: "Desk", Badge: "New", Rating: 4.9, InStock: true, ShortDesc: "Matte stoneware dripper crafted for crisp morning brews."},
			},
			Posts: []PostItem{
				{ID: "mp1", Title: "Top 5 Everyday Tech & Lifestyle Picks for 2026", Excerpt: "Tested favorites from our studio catalog — built for speed and daily comfort.", Category: "Journal", Date: "2026-12-15", Author: "ShopNova Editorial", ReadTime: "3 min read"},
				{ID: "mp2", Title: "Behind the Materials: Recycled Ripstop & Titanium", Excerpt: "Why durable, repairable hardware outlasts fast-fashion accessories.", Category: "Craft", Date: "2026-12-08", Author: "ShopNova Editorial", ReadTime: "4 min read"},
			},
		}
	}
}

func truncateRunesWithEllipsis(s string, maxRunes int) string {
	rs := []rune(s)
	if len(rs) <= maxRunes {
		return s
	}
	if maxRunes <= 3 {
		return string(rs[:maxRunes])
	}
	return string(rs[:maxRunes-3]) + "..."
}
