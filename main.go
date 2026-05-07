package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/joho/godotenv"
)

// UserStats holds parsed IPTorrents user statistics
type UserStats struct {
	Username        string
	Invites         int
	Ratio           float64
	Uploaded        string
	Downloaded      string
	ActiveUploads   int
	ActiveDownloads int
	BonusPoints     float64
}

func main() {

	// Load .env file (OS env vars automatically take priority)
	if err := godotenv.Load(); err != nil {
		// Silently ignore if .env doesn't exist - OS env vars will still work
		if !os.IsNotExist(err) {
			log.Printf("⚠️  Warning: could not load .env file: %v", err)
		}
	}

	// Configuration via environment variables
	cookie := os.Getenv("IPT_COOKIE")
	userAgent := os.Getenv("IPT_USERAGENT")
	if userAgent == "" {
		userAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"
	}

	if cookie == "" {
		log.Fatal("❌ IPT_COOKIE environment variable is required\n   Example: export IPT_COOKIE='uid=123; pass=abc'")
	}

	// Create HTTP client and request
	client := &http.Client{}
	req, err := http.NewRequest("GET", "https://www.iptorrents.com/t", nil)
	if err != nil {
		log.Fatalf("❌ Failed to create request: %v", err)
	}

	req.Header.Set("Cookie", cookie)
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")

	resp, err := client.Do(req)
	if err != nil {
		log.Fatalf("❌ Request failed: %v", err)
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode != http.StatusOK {
		log.Fatalf("❌ HTTP Error: %d %s", resp.StatusCode, resp.Status)
	}

	// Parse HTML document
	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		log.Fatalf("❌ Failed to parse HTML: %v", err)
	}

	// Check for login page (authentication failure indicator)
	if title := strings.ToLower(doc.Find("title").First().Text()); strings.Contains(title, "login") || strings.Contains(title, "iptorrents") && !strings.Contains(title, "welcome") {
		// Additional check: look for login form
		if doc.Find("form[action='/takelogin.php']").Length() > 0 {
			log.Fatal("❌ Authentication failed - cookie may be invalid or expired")
		}
	}

	// Locate target stats div using multiple selector strategies
	var statsDiv *goquery.Selection
	selectors := []string{
		"#Head div.banner div.stats > div > div",
		"#Head > div:nth-child(1) > div:nth-child(2) > div:nth-child(1) > div:nth-child(1)",
		"div.stats > div > div",
	}

	for _, selector := range selectors {
		statsDiv = doc.Find(selector)
		if statsDiv.Length() > 0 {
			break
		}
	}

	if statsDiv == nil || statsDiv.Length() == 0 {
		log.Fatal("❌ Could not locate stats container - page structure may have changed")
	}

	// Parse the statistics
	stats, err := parseStats(statsDiv)
	if err != nil {
		log.Fatalf("❌ Failed to parse stats: %v", err)
	}

	// Display results
	printStats(stats)
}

func parseStats(div *goquery.Selection) (*UserStats, error) {
	stats := &UserStats{}

	// Extract username (remove tooltip text)
	if uname := div.Find("a.uname"); uname.Length() > 0 {
		text := uname.Text()
		stats.Username = strings.TrimSpace(strings.Replace(text, "Profile", "", -1))
	}

	// Extract invites count from "( 5 )" format
	if invites := div.Find("a[href='/invite.php'] b"); invites.Length() > 0 {
		if m := regexp.MustCompile(`\(\s*(\d+)\s*\)`).FindStringSubmatch(invites.Text()); len(m) > 1 {
			fmt.Sscanf(m[1], "%d", &stats.Invites)
		}
	}

	// Extract ratio (floating point number)
	if ratioSpan := div.Find("span.c_ratio"); ratioSpan.Length() > 0 {
		if m := regexp.MustCompile(`([\d.]+)`).FindStringSubmatch(ratioSpan.Text()); len(m) > 1 {
			fmt.Sscanf(m[1], "%f", &stats.Ratio)
		}
	}

	// Extract uploaded/downloaded using icon-based detection
	div.Find("span.tTipWrap").Each(func(i int, s *goquery.Selection) {
		text := s.Text()
		if s.Find("i.fa-upload").Length() > 0 {
			if m := regexp.MustCompile(`([\d.]+\s*[A-Za-z]+)`).FindStringSubmatch(text); len(m) > 1 {
				stats.Uploaded = strings.TrimSpace(m[1])
			}
		}
		if s.Find("i.fa-download").Length() > 0 {
			if m := regexp.MustCompile(`([\d.]+\s*[A-Za-z]+)`).FindStringSubmatch(text); len(m) > 1 {
				stats.Downloaded = strings.TrimSpace(m[1])
			}
		}
	})

	// Extract active torrents (upload/download counts)
	if active := div.Find("a[href^='/peers?u=']"); active.Length() > 0 {
		numbers := regexp.MustCompile(`\d+`).FindAllString(active.Text(), -1)
		if len(numbers) >= 2 {
			fmt.Sscanf(numbers[0], "%d", &stats.ActiveUploads)
			fmt.Sscanf(numbers[1], "%d", &stats.ActiveDownloads)
		}
	}

	// Extract bonus points
	if bonus := div.Find("a[href='/mybonus.php']"); bonus.Length() > 0 {
		if m := regexp.MustCompile(`([\d.]+)`).FindStringSubmatch(bonus.Text()); len(m) > 1 {
			fmt.Sscanf(m[1], "%f", &stats.BonusPoints)
		}
	}

	return stats, nil
}

func printStats(s *UserStats) {
	fmt.Println("\n📊 IPTorrents User Statistics")
	fmt.Println("══════════════════════════════════")
	fmt.Printf("  👤 Username:      %-12s\n", s.Username)
	fmt.Printf("  🎫 Invites:       %-12d\n", s.Invites)
	fmt.Printf("  ⚖️  Ratio:        %-12.3f\n", s.Ratio)
	fmt.Printf("  ⬆️  Uploaded:     %-12s\n", s.Uploaded)
	fmt.Printf("  ⬇️  Downloaded:   %-12s\n", s.Downloaded)
	fmt.Printf("  🔼 Active Up:     %-12d\n", s.ActiveUploads)
	fmt.Printf("  🔽 Active Down:   %-12d\n", s.ActiveDownloads)
	fmt.Printf("  🎁 Bonus Points:  %-12.1f\n", s.BonusPoints)
	fmt.Println("══════════════════════════════════\n")
}
