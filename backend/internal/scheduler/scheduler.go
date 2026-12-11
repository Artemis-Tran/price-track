package scheduler

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"regexp"
	"strconv"
	"sync"
)

type Scheduler struct {
	db      *sql.DB
	scraper *Scraper
}

// maxConcurrentScrapes bounds how many pages are fetched at once.
const maxConcurrentScrapes = 4

// New returns a Scheduler. browser enables the headless-browser fallback.
func New(db *sql.DB, browser bool) *Scheduler {
	scraper := NewScraper()
	scraper.Browser = browser
	return &Scheduler{
		db:      db,
		scraper: scraper,
	}
}

// CheckAllPrices runs a single pass of price checks for all tracked items.
// It blocks until all items have been processed or the context is cancelled.
func (s *Scheduler) CheckAllPrices(ctx context.Context) {
	if s.scraper.Browser {
		if err := s.scraper.Start(); err != nil {
			slog.Warn("Failed to start Playwright scraper, will use HTTP only", "error", err)
		}
		defer s.scraper.Stop()
	}

	slog.Info("Starting price check for all tracked items...")

	rows, err := s.db.QueryContext(ctx, `
		SELECT id, user_id, price_text, product_name, page_url, css_selector, xpath 
		FROM tracked_items
	`)
	if err != nil {
		slog.Error("Failed to fetch tracked items", "error", err)
		return
	}
	defer rows.Close()

	var wg sync.WaitGroup
	sem := make(chan struct{}, maxConcurrentScrapes)

	for rows.Next() {
		var id, userID, priceText, productName, pageURL, cssSelector, xpath string
		if err := rows.Scan(&id, &userID, &priceText, &productName, &pageURL, &cssSelector, &xpath); err != nil {
			slog.Error("Failed to scan item", "error", err)
			continue
		}

		wg.Add(1)
		sem <- struct{}{}
		go func(id, userID, priceText, productName, pageURL, cssSelector, xpath string) {
			defer wg.Done()
			defer func() { <-sem }()
			s.processItem(ctx, id, userID, priceText, productName, pageURL, cssSelector, xpath)
		}(id, userID, priceText, productName, pageURL, cssSelector, xpath)
	}

	wg.Wait()
	slog.Info("Completed price check for all tracked items")
}

// Stop cleans up resources (call this on application shutdown)
func (s *Scheduler) Stop() {
	s.scraper.Stop()
}

func (s *Scheduler) processItem(ctx context.Context, id, userID, oldPriceText, productName, pageURL, cssSelector, xpathSelector string) {
	newPriceText, err := s.scraper.ScrapePrice(pageURL, cssSelector, xpathSelector)
	if err != nil {
		slog.Error("Failed to scrape price", "id", id, "url", pageURL, "error", err)
		if updateErr := s.updateTrackedItemStatus(id, "failed"); updateErr != nil {
			slog.Error("Failed to update scrape status", "id", id, "error", updateErr)
		}
		return
	}

	// Compare prices
	oldPrice, err := parsePrice(oldPriceText)
	if err != nil {
		slog.Warn("Failed to parse old price", "price", oldPriceText, "error", err)
		// We scraped successfully but parsing failed. Techincally a success for the scraper part, but maybe we should flag it?
		// For now, let's mark scraper as success, as the network/selector part worked.
		if updateErr := s.updateTrackedItemStatus(id, "success"); updateErr != nil {
			slog.Error("Failed to update scrape status", "id", id, "error", updateErr)
		}
		return
	}

	newPrice, err := parsePrice(newPriceText)
	if err != nil {
		slog.Warn("Failed to parse new price", "price", newPriceText, "error", err)
		if updateErr := s.updateTrackedItemStatus(id, "success"); updateErr != nil {
			slog.Error("Failed to update scrape status", "id", id, "error", updateErr)
		}
		return
	}

	// Update status to success
	if updateErr := s.updateTrackedItemStatus(id, "success"); updateErr != nil {
		slog.Error("Failed to update scrape status", "id", id, "error", updateErr)
	}

	if newPrice < oldPrice {
		slog.Info("Price drop detected!", "product", productName, "old", oldPrice, "new", newPrice)

		if err := s.updateTrackedItemPrice(id, newPriceText); err != nil {
			slog.Error("Failed to update tracked item price", "id", id, "error", err)
		}

		if err := s.sendNotification(userID, productName, oldPriceText, newPriceText, id); err != nil {
			slog.Error("Failed to send notification", "error", err)
		}
	} else if newPrice > oldPrice {
		slog.Info("Price increase detected!", "product", productName, "old", oldPrice, "new", newPrice)

		if err := s.updateTrackedItemPrice(id, newPriceText); err != nil {
			slog.Error("Failed to update tracked item price", "id", id, "error", err)
		}
	} else {
		slog.Info("No price drop", "product", productName, "old", oldPrice, "new", newPrice)
	}
}

func (s *Scheduler) sendNotification(userID, productName, oldPrice, newPrice, productID string) error {
	title := "Price Drop Alert!"
	message := fmt.Sprintf("Good news! The price for '%s' dropped from %s to %s.", productName, oldPrice, newPrice)

	_, err := s.db.Exec(`
		INSERT INTO notifications (user_id, title, message, type, product_id, old_price, new_price, is_read)
		VALUES ($1, $2, $3, 'price_drop', $4, $5, $6, false)
	`, userID, title, message, productID, oldPrice, newPrice)

	return err
}

func (s *Scheduler) updateTrackedItemPrice(itemID, newPrice string) error {
	_, err := s.db.Exec(`
		UPDATE tracked_items 
		SET price_text = $1 
		WHERE id = $2
	`, newPrice, itemID)

	return err
}

func (s *Scheduler) updateTrackedItemStatus(itemID, status string) error {
	_, err := s.db.Exec(`
		UPDATE tracked_items 
		SET last_scrape_status = $1 
		WHERE id = $2
	`, status, itemID)
	return err
}

func parsePrice(priceStr string) (float64, error) {
	re := regexp.MustCompile(`[^\d\.]`)
	cleaned := re.ReplaceAllString(priceStr, "")

	return strconv.ParseFloat(cleaned, 64)
}
