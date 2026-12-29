package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type Course struct {
	Id         int    `json:"id"`
	Fullname   string `json:"fullname"`
	Shortname  string `json:"shortname"`
	Idnumber   string `json:"idnumber"`
	Categoryid int    `json:"categoryid"`
	Summary    string `json:"summary"`
	Format     string `json:"format"`
	Visible    int    `json:"visible"`
}

type Page struct {
	Id            int    `json:"id"`
	Cmid          int    `json:"cmid"`
	Name          string `json:"name"`
	Title         string `json:"title"`
	Content       string `json:"content"`
	Contentformat int    `json:"contentformat"`
}

type PageResponse struct {
	Pages []Page `json:"pages"`
}

type CoursesResponse struct {
	Courses []Course `json:"courses"`
}

type CourseModule struct {
	Id     int `json:"id"`
	Course int `json:"course"`
}

type CourseModuleResponse struct {
	Cm CourseModule `json:"cm"`
}

type Moodle struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client
	Logger     Logger
}

func NewMoodle(baseURL, token string, logger Logger) *Moodle {
	// Normalize base URL (without trailing slash)
	baseURL = strings.TrimRight(baseURL, "/")
	// Simple default writer if logger is nil
	if logger == nil {
		logger = &noOpLogger{}
	}
	return &Moodle{
		BaseURL:    baseURL,
		Token:      token,
		HTTPClient: &http.Client{Timeout: 30 * time.Second},
		Logger:     logger,
	}
}

func (m *Moodle) doWS(function string, data url.Values) ([]byte, error) {
	endpoint := fmt.Sprintf("%s/webservice/rest/server.php?moodlewsrestformat=json&wstoken=%s&wsfunction=%s",
		m.BaseURL, url.QueryEscape(m.Token), url.QueryEscape(function))
	m.Logger.Debugf("POST %s with data=%v", endpoint, data)
	resp, err := m.HTTPClient.PostForm(endpoint, data)
	if err != nil {
		m.Logger.Errorf("HTTP request failed: %v", err)
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		m.Logger.Errorf("Read response failed: %v", err)
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		m.Logger.Warnf("HTTP status %d; body: %s", resp.StatusCode, string(body))
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}
	// surface Moodle exceptions if present
	var meta map[string]interface{}
	if err := json.Unmarshal(body, &meta); err == nil {
		if ex, ok := meta["exception"]; ok {
			return nil, fmt.Errorf("Moodle exception: %v", ex)
		}
		if errVal, ok := meta["error"]; ok {
			return nil, fmt.Errorf("Moodle error: %v", errVal)
		}
	}
	return body, nil
}

func (m *Moodle) GetCourse(courseID int) (*Course, error) {
	data := url.Values{}
	data.Set("courseids[0]", strconv.Itoa(courseID))
	body, err := m.doWS("core_course_get_courses", data)
	if err != nil {
		return nil, err
	}
	var resp CoursesResponse
	if err := json.Unmarshal(body, &resp); err == nil {
		if len(resp.Courses) > 0 {
			return &resp.Courses[0], nil
		}
		// try alternative shape: top-level array
		var alt []Course
		if err := json.Unmarshal(body, &alt); err == nil && len(alt) > 0 {
			return &alt[0], nil
		}
	}
	return nil, fmt.Errorf("unable to decode Moodle response for course %d", courseID)
}

func (m *Moodle) FindCourse(ref string) (*Course, error) {
	if id, err := strconv.Atoi(ref); err == nil && id > 0 {
		c, err := m.GetCourse(id)
		if err == nil && c != nil {
			return c, nil
		}
	}
	// Search all courses by idnumber or shortname
	body, err := m.doWS("core_course_get_courses", url.Values{})
	if err != nil {
		return nil, err
	}
	var courses []Course
	var resp CoursesResponse
	if err := json.Unmarshal(body, &resp); err == nil && len(resp.Courses) > 0 {
		courses = resp.Courses
	} else {
		_ = json.Unmarshal(body, &courses)
	}
	for _, c := range courses {
		if strings.EqualFold(c.Idnumber, ref) || strings.EqualFold(c.Shortname, ref) || strconv.Itoa(c.Id) == ref {
			return &c, nil
		}
	}
	return nil, fmt.Errorf("course reference %q not found in Moodle", ref)
}

func (m *Moodle) GetCourseModule(cmid int) (*CourseModule, error) {
	if err := validatePositiveID("cmid", cmid); err != nil {
		return nil, err
	}
	data := url.Values{}
	data.Set("cmid", strconv.Itoa(cmid))
	body, err := m.doWS("core_course_get_course_module", data)
	if err != nil {
		return nil, err
	}
	var resp CourseModuleResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("failed to decode course module response: %w", err)
	}
	if resp.Cm.Course <= 0 {
		return nil, fmt.Errorf("could not resolve course id for cmid %d: %s", cmid, string(body))
	}
	return &resp.Cm, nil
}

func (m *Moodle) DuplicateCourse(srcCourseID int, newFullName string, newShortName string, categoryID int) (*Course, error) {
	data := url.Values{}
	data.Set("courseid", strconv.Itoa(srcCourseID))
	data.Set("fullname", newFullName)
	data.Set("shortname", newShortName)
	if categoryID > 0 {
		data.Set("categoryid", strconv.Itoa(categoryID))
	}
	data.Set("visible", "1")
	data.Set("options[0][name]", "activities")
	data.Set("options[0][value]", "1")
	data.Set("options[1][name]", "blocks")
	data.Set("options[1][value]", "1")
	data.Set("options[2][name]", "filters")
	data.Set("options[2][value]", "1")

	body, err := m.doWS("core_course_duplicate_course", data)
	if err != nil {
		return nil, err
	}

	var result struct {
		Id        int    `json:"id"`
		Shortname string `json:"shortname"`
	}
	if err := json.Unmarshal(body, &result); err == nil && result.Id > 0 {
		return &Course{
			Id:        result.Id,
			Fullname:  newFullName,
			Shortname: result.Shortname,
		}, nil
	}
	return nil, fmt.Errorf("failed to decode duplicate course response: %s", string(body))
}

func (m *Moodle) CreateCourse(srcCourse Course, newFullName string, newShortName string) (*Course, error) {
	fullname := newFullName
	if fullname == "" {
		fullname = srcCourse.Fullname + " (Copy)"
	}
	shortname := newShortName
	if shortname == "" {
		ts := time.Now().Format("20060102150405")
		shortname = strings.ReplaceAll(srcCourse.Shortname, " ", "_") + "_copy_" + ts
	}
	data := url.Values{}
	data.Set("courses[0][fullname]", fullname)
	data.Set("courses[0][shortname]", shortname)
	data.Set("courses[0][categoryid]", strconv.Itoa(srcCourse.Categoryid))
	if srcCourse.Summary != "" {
		data.Set("courses[0][summary]", srcCourse.Summary)
	}
	if srcCourse.Format != "" {
		data.Set("courses[0][format]", srcCourse.Format)
	} else {
		data.Set("courses[0][format]", "topics")
	}
	data.Set("courses[0][visible]", "1")
	body, err := m.doWS("core_course_create_courses", data)
	if err != nil {
		return nil, err
	}
	var resp CoursesResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("failed to decode create response: %w", err)
	}
	if len(resp.Courses) == 0 {
		return nil, fmt.Errorf("no course returned after creation; raw: %s", string(body))
	}
	return &resp.Courses[0], nil
}

func (m *Moodle) GetPages(courseID int) ([]Page, error) {
	data := url.Values{}
	data.Set("courseids[0]", strconv.Itoa(courseID))
	body, err := m.doWS("mod_page_get_pages_by_courses", data)
	if err == nil {
		var resp PageResponse
		if json.Unmarshal(body, &resp) == nil && len(resp.Pages) > 0 {
			return resp.Pages, nil
		}
	}

	// Fallback to core_page_get_pages
	dataAlt := url.Values{}
	dataAlt.Set("courseid", strconv.Itoa(courseID))
	body, err = m.doWS("core_page_get_pages", dataAlt)
	if err != nil {
		return nil, err
	}
	var resp PageResponse
	if err := json.Unmarshal(body, &resp); err == nil {
		if len(resp.Pages) > 0 {
			return resp.Pages, nil
		}
	}
	var arr []Page
	if err := json.Unmarshal(body, &arr); err == nil {
		return arr, nil
	}
	var mmap map[string]interface{}
	if err := json.Unmarshal(body, &mmap); err == nil {
		if pages, ok := mmap["pages"].([]interface{}); ok {
			var out []Page
			for _, p := range pages {
				bb, _ := json.Marshal(p)
				var page Page
				if err := json.Unmarshal(bb, &page); err == nil {
					out = append(out, page)
				}
			}
			if len(out) > 0 {
				return out, nil
			}
		}
	}
	return nil, fmt.Errorf("failed to parse pages response")
}

func (m *Moodle) CreatePage(courseID int, name string, content string, contentFormat int) (*Page, error) {
	data := url.Values{}
	data.Set("pages[0][courseid]", strconv.Itoa(courseID))
	if name != "" {
		data.Set("pages[0][name]", name)
	}
	if content != "" {
		data.Set("pages[0][content]", content)
	}
	data.Set("pages[0][contentformat]", strconv.Itoa(contentFormat))
	body, err := m.doWS("core_page_create_pages", data)
	if err != nil {
		return nil, err
	}
	var resp PageResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("failed to decode create page response: %w", err)
	}
	if len(resp.Pages) == 0 {
		return nil, fmt.Errorf("no page returned after create")
	}
	return &resp.Pages[0], nil
}

func (m *Moodle) UpdatePage(courseID int, pageID int, newContent string, contentFormat int) error {
	data := url.Values{}
	data.Set("pages[0][id]", strconv.Itoa(pageID))
	data.Set("pages[0][content]", newContent)
	data.Set("pages[0][contentformat]", strconv.Itoa(contentFormat))
	_, err := m.doWS("core_page_update_pages", data)
	return err
}

func (m *Moodle) CopyPageFromSourceToDestination(sourceCourseID, destCourseID int, pageName string) error {
	pages, err := m.GetPages(sourceCourseID)
	if err != nil {
		return err
	}
	var toCopy *Page
	if pageName != "" {
		for i := range pages {
			if strings.EqualFold(pages[i].Name, pageName) || strings.EqualFold(pages[i].Title, pageName) {
				toCopy = &pages[i]
				break
			}
		}
	} else if len(pages) > 0 {
		toCopy = &pages[0]
	}
	if toCopy == nil {
		return fmt.Errorf("no matching page found in source (name=%q)", pageName)
	}
	_, err = m.CreatePage(destCourseID, toCopy.Name, toCopy.Content, toCopy.Contentformat)
	return err
}

func (m *Moodle) UpdateOrCreatePageInCourse(courseID int, pageName string, newContent string, contentFormat int) error {
	pages, err := m.GetPages(courseID)
	if err != nil {
		return err
	}
	for _, p := range pages {
		if p.Name == pageName || p.Title == pageName {
			return m.UpdatePage(courseID, p.Id, newContent, contentFormat)
		}
	}
	// Not found -> create
	_, err = m.CreatePage(courseID, pageName, newContent, contentFormat)
	return err
}

func (m *Moodle) CreatePagePlugin(courseID int, name string, content string, section int) (*Page, error) {
	if err := validatePositiveID("courseid", courseID); err != nil {
		return nil, err
	}
	data := url.Values{}
	data.Set("courseid", strconv.Itoa(courseID))
	data.Set("name", name)
	data.Set("content", content)
	data.Set("section", strconv.Itoa(section))
	body, err := m.doWS("local_autungpage_create_page", data)
	if err != nil {
		return nil, err
	}
	var res struct {
		Status  bool   `json:"status"`
		Pageid  int    `json:"pageid"`
		Cmid    int    `json:"cmid"`
		Name    string `json:"name"`
		Content string `json:"content"`
	}
	if err := json.Unmarshal(body, &res); err == nil && res.Pageid > 0 {
		return &Page{
			Id:      res.Pageid,
			Cmid:    res.Cmid,
			Name:    res.Name,
			Content: res.Content,
		}, nil
	}
	return nil, fmt.Errorf("failed to create page via plugin: %s", string(body))
}

func (m *Moodle) UpdatePagePlugin(pageID int, name string, content string) error {
	return m.updatePagePlugin(pageID, 0, name, content)
}

// UpdatePagePluginByCMID resolves the owning course for cmid first (via
// core_course_get_course_module) so the caller can confirm which course is
// about to be modified, then updates the page using cmid directly — the
// resolved course id is never sent to local_autungpage_update_page.
func (m *Moodle) UpdatePagePluginByCMID(cmid int, name string, content string) (int, error) {
	cm, err := m.GetCourseModule(cmid)
	if err != nil {
		return 0, fmt.Errorf("failed to confirm course for cmid %d: %w", cmid, err)
	}
	m.Logger.Infof("cmid %d belongs to course %d; proceeding with update", cmid, cm.Course)
	if err := m.updatePagePlugin(0, cmid, name, content); err != nil {
		return cm.Course, err
	}
	return cm.Course, nil
}

func (m *Moodle) updatePagePlugin(pageID, cmid int, name string, content string) error {
	if pageID <= 0 && cmid <= 0 {
		return fmt.Errorf("either pageid or cmid must be a positive integer")
	}
	if pageID > 0 {
		if err := validatePositiveID("pageid", pageID); err != nil {
			return err
		}
	}
	if cmid > 0 {
		if err := validatePositiveID("cmid", cmid); err != nil {
			return err
		}
	}

	data := url.Values{}
	if pageID > 0 {
		data.Set("pageid", strconv.Itoa(pageID))
	}
	if cmid > 0 {
		data.Set("cmid", strconv.Itoa(cmid))
	}
	if name != "" {
		data.Set("name", name)
	}
	if content != "" {
		data.Set("content", content)
	}
	body, err := m.doWS("local_autungpage_update_page", data)
	if err != nil {
		return err
	}
	var res struct {
		Status bool `json:"status"`
	}
	if err := json.Unmarshal(body, &res); err == nil && res.Status {
		return nil
	}
	return fmt.Errorf("failed to update page via plugin: %s", string(body))
}

// noOpLogger is defined in logger.go

func validatePositiveID(name string, value int) error {
	if value <= 0 {
		return fmt.Errorf("%s must be a positive integer, got %d", name, value)
	}
	return nil
}
