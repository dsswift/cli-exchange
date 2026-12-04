package graph

import (
	"encoding/json"
	"fmt"
	"net/url"
	"time"
)

var calendarSelectFields = "id,name,isDefaultCalendar,owner,color"
var eventSelectFields = "id,subject,start,end,location,isAllDay,showAs,organizer,attendees,body,recurrence,webLink,onlineMeetingUrl"

func (c *GraphClient) ListCalendars() ([]Calendar, error) {
	params := url.Values{}
	params.Set("$select", calendarSelectFields)

	data, err := c.do("GET", "/me/calendars", params, nil)
	if err != nil {
		return nil, err
	}

	var resp listResponse[Calendar]
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parsing calendars: %w", err)
	}
	return resp.Value, nil
}

// ListEventsOptions bounds a calendar view. End is exclusive; a zero End
// reads a year past Start.
type ListEventsOptions struct {
	CalendarID string
	Start      time.Time
	End        time.Time
	Limit      int
}

// ListEvents reads the calendar view, which expands each recurring series
// into its occurrences within the window. The plain events list holds only a
// series' master, dated at its first occurrence, so it misses recurring
// meetings.
func (c *GraphClient) ListEvents(opts ListEventsOptions) ([]Event, error) {
	path := "/me/calendarView"
	if opts.CalendarID != "" {
		path = fmt.Sprintf("/me/calendars/%s/calendarView", opts.CalendarID)
	}

	end := opts.End
	if end.IsZero() {
		end = opts.Start.AddDate(1, 0, 0)
	}

	params := url.Values{}
	params.Set("startDateTime", opts.Start.UTC().Format(time.RFC3339))
	params.Set("endDateTime", end.UTC().Format(time.RFC3339))
	params.Set("$select", eventSelectFields)
	params.Set("$orderby", "start/dateTime asc")

	limit := opts.Limit
	if limit <= 0 {
		limit = 25
	}
	if limit > 100 {
		limit = 100
	}
	params.Set("$top", fmt.Sprintf("%d", limit))

	data, err := c.do("GET", path, params, nil)
	if err != nil {
		return nil, err
	}

	var resp listResponse[Event]
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parsing events: %w", err)
	}
	return resp.Value, nil
}

func (c *GraphClient) GetEvent(id string) (*Event, error) {
	params := url.Values{}
	params.Set("$select", eventSelectFields)

	data, err := c.do("GET", fmt.Sprintf("/me/events/%s", id), params, nil)
	if err != nil {
		return nil, err
	}

	var event Event
	if err := json.Unmarshal(data, &event); err != nil {
		return nil, fmt.Errorf("parsing event: %w", err)
	}
	return &event, nil
}

type GetScheduleOptions struct {
	Emails          []string
	StartTime       time.Time
	EndTime         time.Time
	Timezone        string
	IntervalMinutes int
}

func (c *GraphClient) GetSchedule(opts GetScheduleOptions) ([]ScheduleInformation, error) {
	interval := opts.IntervalMinutes
	if interval <= 0 {
		interval = 30
	}

	body := map[string]any{
		"schedules":                opts.Emails,
		"startTime":               map[string]string{"dateTime": opts.StartTime.Format("2006-01-02T15:04:05"), "timeZone": opts.Timezone},
		"endTime":                 map[string]string{"dateTime": opts.EndTime.Format("2006-01-02T15:04:05"), "timeZone": opts.Timezone},
		"availabilityViewInterval": fmt.Sprintf("%d", interval),
	}

	data, err := c.do("POST", "/me/calendar/getSchedule", nil, body)
	if err != nil {
		return nil, err
	}

	var resp listResponse[ScheduleInformation]
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parsing schedule: %w", err)
	}
	return resp.Value, nil
}
