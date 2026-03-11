package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/fatih/color"
	"github.com/joho/godotenv"
)

const baseURL = "https://boisestatecanvas.instructure.com/api/v1"

type Course struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Code string `json:"course_code"`
}

type TodoItem struct {
	Type              string `json:"type"`
	Ignore            string `json:"ignore"`
	HTMLURL           string `json:"html_url"`
	NeedsGradingCount *int   `json:"needs_grading_count,omitempty"`

	Assignment *struct {
		ID          int     `json:"id"`
		Name        string  `json:"name"`
		Description string  `json:"description"`
		DueAt       *string `json:"due_at"`
		HTMLURL     string  `json:"html_url"`
		CourseID    int     `json:"course_id"`
	} `json:"assignment,omitempty"`

	ContextName string `json:"context_name,omitempty"`
	CourseID    int    `json:"course_id,omitempty"`
}

func main() {
	_ = godotenv.Load()

	limit := flag.Int("limit", 10, "Limit number of TODO items displayed")
	coursesOnly := flag.Bool("courses-only", false, "Show only course list")
	courseFilter := flag.String("course", "", "Filter TODO items by course name")
	flag.Parse()

	token := strings.TrimSpace(os.Getenv("CANVAS_API_TOKEN"))
	if token == "" {
		fmt.Println("Error: CANVAS_API_TOKEN is missing.")
		os.Exit(1)
	}

	client := &http.Client{Timeout: 20 * time.Second}

	courses, err := fetchAllCourses(client, token)
	if err != nil {
		exitWithError(err)
	}

	todos, err := fetchAllTodos(client, token)
	if err != nil {
		exitWithError(err)
	}

	courseMap := make(map[int]string)
	for _, c := range courses {
		courseMap[c.ID] = c.Name
	}

	filteredTodos := todos

	if *courseFilter != "" {
		filtered := []TodoItem{}

		for _, item := range todos {
			courseID := item.CourseID

			if item.Assignment != nil && item.Assignment.CourseID != 0 {
				courseID = item.Assignment.CourseID
			}

			courseName := courseMap[courseID]

			if strings.Contains(strings.ToLower(courseName), strings.ToLower(*courseFilter)) {
				filtered = append(filtered, item)
			}
		}

		filteredTodos = filtered
	}

	if len(filteredTodos) > *limit {
		filteredTodos = filteredTodos[:*limit]
	}

	printCourses(courses)

	if *coursesOnly {
		return
	}

	fmt.Println()

	if *courseFilter != "" {
		color.Magenta("Filtering TODO items by course: %s", *courseFilter)
		fmt.Println()
	}

	printTodos(filteredTodos, courseMap)
}

func fetchAllCourses(client *http.Client, token string) ([]Course, error) {
	firstURL := baseURL + "/courses?enrollment_state=active&per_page=100"
	var all []Course

	err := fetchPaginated(client, token, firstURL, func(body []byte) error {
		var page []Course
		if err := json.Unmarshal(body, &page); err != nil {
			return fmt.Errorf("failed to parse courses JSON: %w", err)
		}
		all = append(all, page...)
		return nil
	})
	if err != nil {
		return nil, err
	}

	sort.Slice(all, func(i, j int) bool {
		return strings.ToLower(all[i].Name) < strings.ToLower(all[j].Name)
	})

	return all, nil
}

func fetchAllTodos(client *http.Client, token string) ([]TodoItem, error) {
	firstURL := baseURL + "/users/self/todo?per_page=100"
	var all []TodoItem

	err := fetchPaginated(client, token, firstURL, func(body []byte) error {
		var page []TodoItem
		if err := json.Unmarshal(body, &page); err != nil {
			return fmt.Errorf("failed to parse todo JSON: %w", err)
		}
		all = append(all, page...)
		return nil
	})
	if err != nil {
		return nil, err
	}

	sort.Slice(all, func(i, j int) bool {
		ti := dueTime(all[i])
		tj := dueTime(all[j])

		if ti.IsZero() && tj.IsZero() {
			return titleOf(all[i]) < titleOf(all[j])
		}
		if ti.IsZero() {
			return false
		}
		if tj.IsZero() {
			return true
		}
		return ti.Before(tj)
	})

	return all, nil
}

func fetchPaginated(client *http.Client, token, startURL string, handlePage func([]byte) error) error {
	nextURL := startURL

	for nextURL != "" {
		req, err := http.NewRequest(http.MethodGet, nextURL, nil)
		if err != nil {
			return fmt.Errorf("failed to create request: %w", err)
		}

		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Accept", "application/json")

		resp, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("request failed: %w", err)
		}

		body, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			return fmt.Errorf("failed to read response body: %w", readErr)
		}

		if resp.StatusCode == http.StatusUnauthorized {
			return errors.New("Canvas rejected your token (401 Unauthorized). Double-check your token and whether student tokens are enabled")
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return fmt.Errorf("Canvas API error: %s\nResponse: %s", resp.Status, strings.TrimSpace(string(body)))
		}

		if err := handlePage(body); err != nil {
			return err
		}

		nextURL = parseNextLink(resp.Header.Get("Link"))
	}

	return nil
}

func parseNextLink(linkHeader string) string {
	// Example:
	// <https://...page=2>; rel="next", <https://...page=3>; rel="last"
	if linkHeader == "" {
		return ""
	}

	parts := strings.Split(linkHeader, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if strings.Contains(part, `rel="next"`) {
			start := strings.Index(part, "<")
			end := strings.Index(part, ">")
			if start >= 0 && end > start {
				return part[start+1 : end]
			}
		}
	}
	return ""
}

func dueTime(item TodoItem) time.Time {
	if item.Assignment == nil || item.Assignment.DueAt == nil || *item.Assignment.DueAt == "" {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339, *item.Assignment.DueAt)
	if err != nil {
		return time.Time{}
	}
	return t
}

func titleOf(item TodoItem) string {
	if item.Assignment != nil && item.Assignment.Name != "" {
		return item.Assignment.Name
	}
	if item.ContextName != "" {
		return item.ContextName
	}
	return "Untitled item"
}

func printCourses(courses []Course) {
	color.Green("Your Active Courses")
	fmt.Println(strings.Repeat("=", 50))

	if len(courses) == 0 {
		fmt.Println("No active courses found.")
		return
	}

	for _, c := range courses {
		if c.Code != "" {
			fmt.Printf("- %s (%s) [ID: %d]\n", c.Name, c.Code, c.ID)
		} else {
			fmt.Printf("- %s [ID: %d]\n", c.Name, c.ID)
		}
	}
}

func printTodos(todos []TodoItem, courseMap map[int]string) {
	color.Cyan("Canvas TODO Items")
	fmt.Println(strings.Repeat("=", 50))

	if len(todos) == 0 {
		fmt.Println("No TODO items found.")
		return
	}

	for i, item := range todos {
		title := titleOf(item)

		courseName := "Unknown Course"
		courseID := item.CourseID
		if item.Assignment != nil && item.Assignment.CourseID != 0 {
			courseID = item.Assignment.CourseID
		}
		if name, ok := courseMap[courseID]; ok {
			courseName = name
		}

		fmt.Printf("%d. %s\n", i+1, title)
		fmt.Printf("   Course: %s\n", courseName)

		due := dueTime(item)
		if due.IsZero() {
			fmt.Println("   Due: No due date")
		} else {

			formatted := due.Local().Format("Jan 2, 2006 3:04 PM")
			now := time.Now()

			if due.Before(now) {
				color.Red("   Due: %s (OVERDUE)", formatted)
			} else if due.Before(now.Add(48 * time.Hour)) {
				color.Yellow("   Due: %s (SOON)", formatted)
			} else {
				fmt.Printf("   Due: %s\n", formatted)
			}
		}

		urlStr := item.HTMLURL
		if item.Assignment != nil && item.Assignment.HTMLURL != "" {
			urlStr = item.Assignment.HTMLURL
		}
		if urlStr != "" {
			fmt.Printf("   Link: %s\n", urlStr)
		}

		fmt.Println()
	}
}

func exitWithError(err error) {
	fmt.Println("Error:", err)
	os.Exit(1)
}

// Optional helper if you want to validate URLs later.
func mustParseURL(raw string) *url.URL {
	u, _ := url.Parse(raw)
	return u
}
