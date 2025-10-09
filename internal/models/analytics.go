package models

import (
	"context"
	"github.com/ntiGideon/ent"
	"github.com/ntiGideon/ent/click"
	"github.com/ntiGideon/ent/link"
	"github.com/ntiGideon/ent/user"
	"time"
)

type AnalyticsModel struct {
	DB *ent.Client
}

func (m *AnalyticsModel) GetAnalyticsData(ctx context.Context, userId int, dateRange DateRange) (*AnalyticsData, error) {
	userData, err := m.DB.User.
		Query().
		Where(user.ID(userId)).
		WithProfile().
		First(ctx)
	if err != nil {
		return nil, err
	}

	// Get links for the user
	links, err := m.DB.Link.
		Query().
		Where(link.HasUserWith(user.ID(userId))).
		All(ctx)
	if err != nil {
		return nil, err
	}

	// Calculate date range
	startDate, endDate := m.calculateDateRange(dateRange)

	// Get total clicks in date range
	totalClicks, err := m.getTotalClicks(ctx, userId, startDate, endDate)
	if err != nil {
		return nil, err
	}

	// Get profile views (you might want to track this separately)
	profileViews, err := m.getProfileViews(ctx, userId, startDate, endDate)
	if err != nil {
		profileViews = totalClicks / 2 // Fallback calculation
	}

	// Get top performing links
	topLinks, err := m.getTopLinks(ctx, userId, startDate, endDate, 5)
	if err != nil {
		return nil, err
	}

	// Get geographic data
	topLocations, err := m.getTopLocations(ctx, userId, startDate, endDate, 5)
	if err != nil {
		return nil, err
	}

	// Get device breakdown
	deviceBreakdown, err := m.getDeviceBreakdown(ctx, userId, startDate, endDate)
	if err != nil {
		return nil, err
	}

	// Get all links with analytics
	allLinksAnalytics, err := m.getAllLinksAnalytics(ctx, userId, startDate, endDate)
	if err != nil {
		return nil, err
	}

	// Calculate CTR (Click Through Rate)
	ctr := m.calculateCTR(totalClicks, profileViews)

	data := &AnalyticsData{
		User:            userData,
		Profile:         userData.Edges.Profile,
		TotalClicks:     totalClicks,
		ProfileViews:    profileViews,
		TotalLinks:      len(links),
		CTR:             ctr,
		TopLinks:        topLinks,
		TopLocations:    topLocations,
		DeviceBreakdown: deviceBreakdown,
		AllLinks:        allLinksAnalytics,
		TimeRange:       dateRange.Range,
		StartDate:       startDate,
		EndDate:         endDate,
	}

	return data, nil
}

func (m *AnalyticsModel) calculateDateRange(dateRange DateRange) (time.Time, time.Time) {
	endDate := time.Now()
	var startDate time.Time

	switch dateRange.Range {
	case "7d":
		startDate = endDate.AddDate(0, 0, -7)
	case "30d":
		startDate = endDate.AddDate(0, 0, -30)
	case "90d":
		startDate = endDate.AddDate(0, 0, -90)
	case "1y":
		startDate = endDate.AddDate(-1, 0, 0)
	case "custom":
		if !dateRange.StartDate.IsZero() && !dateRange.EndDate.IsZero() {
			startDate = dateRange.StartDate
			endDate = dateRange.EndDate
		} else {
			// Default to 30 days if custom range not provided
			startDate = endDate.AddDate(0, 0, -30)
		}
	default:
		// Default to 30 days
		startDate = endDate.AddDate(0, 0, -30)
	}

	return startDate, endDate
}

func (m *AnalyticsModel) getTotalClicks(ctx context.Context, userId int, startDate, endDate time.Time) (int, error) {
	count, err := m.DB.Click.
		Query().
		Where(
			click.HasUserWith(user.ID(userId)),
			click.TimestampGTE(startDate),
			click.TimestampLTE(endDate),
		).
		Count(ctx)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (m *AnalyticsModel) getProfileViews(ctx context.Context, userId int, startDate, endDate time.Time) (int, error) {
	// This is a simplified implementation
	// In a real app, you might track profile views separately
	count, err := m.DB.Click.
		Query().
		Where(
			click.HasUserWith(user.ID(userId)),
			click.TimestampGTE(startDate),
			click.TimestampLTE(endDate),
		).
		Count(ctx)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (m *AnalyticsModel) getTopLinks(ctx context.Context, userId int, startDate, endDate time.Time, limit int) ([]TopLink, error) {
	links, err := m.DB.Link.
		Query().
		Where(
			link.HasUserWith(user.ID(userId)),
		).
		WithClicks(func(cq *ent.ClickQuery) {
			cq.Where(
				click.TimestampGTE(startDate),
				click.TimestampLTE(endDate),
			)
		}).
		All(ctx)
	if err != nil {
		return nil, err
	}

	var topLinks []TopLink
	totalClicks := 0

	// Calculate total clicks first
	for _, l := range links {
		totalClicks += len(l.Edges.Clicks)
	}

	// Create TopLink objects
	for _, l := range links {
		clickCount := len(l.Edges.Clicks)
		if clickCount > 0 {
			percentage := 0.0
			if totalClicks > 0 {
				percentage = (float64(clickCount) / float64(totalClicks)) * 100
			}

			topLinks = append(topLinks, TopLink{
				ID:         l.ID,
				Title:      l.Title,
				URL:        l.URL,
				Icon:       l.Icon,
				ClickCount: clickCount,
				Percentage: percentage,
			})
		}
	}

	// Sort by click count (descending) and limit results
	if len(topLinks) > limit {
		// Simple sorting - in production, you might want more efficient sorting
		for i := 0; i < len(topLinks)-1; i++ {
			for j := i + 1; j < len(topLinks); j++ {
				if topLinks[i].ClickCount < topLinks[j].ClickCount {
					topLinks[i], topLinks[j] = topLinks[j], topLinks[i]
				}
			}
		}
		topLinks = topLinks[:limit]
	}

	return topLinks, nil
}

func (m *AnalyticsModel) getTopLocations(ctx context.Context, userId int, startDate, endDate time.Time, limit int) ([]LocationData, error) {
	// Group clicks by country
	clicks, err := m.DB.Click.
		Query().
		Where(
			click.HasUserWith(user.ID(userId)),
			click.TimestampGTE(startDate),
			click.TimestampLTE(endDate),
			click.CountryNotNil(),
		).
		All(ctx)
	if err != nil {
		return nil, err
	}

	// Count by country
	countryCounts := make(map[string]int)
	total := 0

	for _, click := range clicks {
		if click.Country != "" {
			countryCounts[click.Country]++
			total++
		}
	}

	var locations []LocationData
	for country, count := range countryCounts {
		percentage := 0.0
		if total > 0 {
			percentage = (float64(count) / float64(total)) * 100
		}

		locations = append(locations, LocationData{
			Country:    country,
			Clicks:     count,
			Percentage: percentage,
		})
	}

	// Sort by count (descending) and limit
	if len(locations) > limit {
		for i := 0; i < len(locations)-1; i++ {
			for j := i + 1; j < len(locations); j++ {
				if locations[i].Clicks < locations[j].Clicks {
					locations[i], locations[j] = locations[j], locations[i]
				}
			}
		}
		locations = locations[:limit]
	}

	return locations, nil
}

func (m *AnalyticsModel) getDeviceBreakdown(ctx context.Context, userId int, startDate, endDate time.Time) ([]DeviceData, error) {
	// This is a simplified implementation
	// In a real app, you'd parse user_agent to get device info
	clicks, err := m.DB.Click.
		Query().
		Where(
			click.HasUserWith(user.ID(userId)),
			click.TimestampGTE(startDate),
			click.TimestampLTE(endDate),
		).
		All(ctx)
	if err != nil {
		return nil, err
	}

	// Simplified device detection based on user_agent
	mobileCount := 0
	desktopCount := 0
	tabletCount := 0
	otherCount := 0

	for _, c := range clicks {
		ua := c.UserAgent
		if ua == "" {
			otherCount++
			continue
		}

		// Very basic device detection
		switch {
		case contains(ua, "Mobile"):
			mobileCount++
		case contains(ua, "Tablet"):
			tabletCount++
		case contains(ua, "Windows") || contains(ua, "Macintosh") || contains(ua, "Linux"):
			desktopCount++
		default:
			otherCount++
		}
	}

	total := len(clicks)
	deviceData := []DeviceData{
		{Device: "Mobile", Clicks: mobileCount, Percentage: calculatePercentage(mobileCount, total), Color: "#701C1C"},
		{Device: "Desktop", Clicks: desktopCount, Percentage: calculatePercentage(desktopCount, total), Color: "#667eea"},
		{Device: "Tablet", Clicks: tabletCount, Percentage: calculatePercentage(tabletCount, total), Color: "#f093fb"},
		{Device: "Other", Clicks: otherCount, Percentage: calculatePercentage(otherCount, total), Color: "#10b981"},
	}

	return deviceData, nil
}

func (m *AnalyticsModel) getAllLinksAnalytics(ctx context.Context, userId int, startDate, endDate time.Time) ([]LinkAnalytics, error) {
	links, err := m.DB.Link.
		Query().
		Where(link.HasUserWith(user.ID(userId))).
		WithClicks(func(cq *ent.ClickQuery) {
			cq.Where(
				click.TimestampGTE(startDate),
				click.TimestampLTE(endDate),
			)
		}).
		All(ctx)
	if err != nil {
		return nil, err
	}

	var analytics []LinkAnalytics
	for _, l := range links {
		clickCount := len(l.Edges.Clicks)

		// Calculate unique visitors (simplified - count distinct IPs)
		uniqueIPs := make(map[string]bool)
		for _, click := range l.Edges.Clicks {
			if click.IPAddress != "" {
				uniqueIPs[click.IPAddress] = true
			}
		}
		uniqueVisitors := len(uniqueIPs)

		// Calculate CTR (simplified)
		ctr := 0.0
		if uniqueVisitors > 0 {
			ctr = (float64(clickCount) / float64(uniqueVisitors)) * 100
		}

		// Calculate trend (simplified - compare with previous period)
		previousClicks, _ := m.getLinkClicksInPeriod(ctx, l.ID, startDate.AddDate(0, 0, -30), startDate)
		change := 0.0
		trendPositive := true
		if previousClicks > 0 {
			change = ((float64(clickCount) - float64(previousClicks)) / float64(previousClicks)) * 100
			trendPositive = change >= 0
		}

		analytics = append(analytics, LinkAnalytics{
			ID:             l.ID,
			Title:          l.Title,
			URL:            l.URL,
			Icon:           l.Icon,
			ClickCount:     clickCount,
			UniqueVisitors: uniqueVisitors,
			CTR:            ctr,
			Status:         string(l.Status),
			TrendPositive:  trendPositive,
			Change:         change,
			CreatedAt:      l.CreatedAt,
		})
	}

	return analytics, nil
}

func (m *AnalyticsModel) getLinkClicksInPeriod(ctx context.Context, linkId int, startDate, endDate time.Time) (int, error) {
	count, err := m.DB.Click.
		Query().
		Where(
			click.HasLinkWith(link.ID(linkId)),
			click.TimestampGTE(startDate),
			click.TimestampLTE(endDate),
		).
		Count(ctx)
	return count, err
}

func (m *AnalyticsModel) calculateCTR(clicks, views int) float64 {
	if views == 0 {
		return 0.0
	}
	return (float64(clicks) / float64(views)) * 100
}

// Helper functions
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && (s[:len(substr)] == substr || contains(s[1:], substr)))
}

func calculatePercentage(count, total int) float64 {
	if total == 0 {
		return 0.0
	}
	return (float64(count) / float64(total)) * 100
}
