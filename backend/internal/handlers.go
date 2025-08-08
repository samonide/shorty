package internal

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"gorm.io/gorm"
)

type Env struct {
	DB      *gorm.DB
	V       *validator.Validate
	BaseURL string
}

var charset = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")

func randCode(n int) string {
	b := make([]rune, n)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

type shortenReq struct {
	URL     string `json:"url" validate:"required,url"`
	Custom  string `json:"custom" validate:"omitempty,alphanum,min=3,max=16"`
	Expires *int64 `json:"expiresInSeconds" validate:"omitempty,min=60,max=31536000"`
}

type linkResp struct {
	Code      string     `json:"code"`
	ShortURL  string     `json:"shortUrl"`
	Target    string     `json:"target"`
	Clicks    int64      `json:"clicks"`
	ExpiresAt *time.Time `json:"expiresAt,omitempty"`
	CreatedAt time.Time  `json:"createdAt"`
}

func (e *Env) shortURL(code string) string {
	return strings.TrimRight(e.BaseURL, "/") + "/" + code
}

func (e *Env) CreateLink(c *gin.Context) {
	var req shortenReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json"})
		return
	}
	if err := e.V.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	code := req.Custom
	if code != "" {
		code = strings.ToLower(code)
	}
	if code == "" {
		for {
			code = randCode(7)
			var cnt int64
			e.DB.Model(&Link{}).Where("code = ?", code).Count(&cnt)
			if cnt == 0 {
				break
			}
		}
	} else {
		var cnt int64
		e.DB.Model(&Link{}).Where("code = ?", code).Count(&cnt)
		if cnt > 0 {
			c.JSON(http.StatusConflict, gin.H{"error": "custom code already exists"})
			return
		}
	}

	var expiresAt *time.Time
	if req.Expires != nil {
		v := time.Now().Add(time.Duration(*req.Expires) * time.Second)
		expiresAt = &v
	}
	// ensure URL has scheme
	target := req.URL
	if !strings.HasPrefix(strings.ToLower(target), "http://") && !strings.HasPrefix(strings.ToLower(target), "https://") {
		target = "https://" + target
	}
	link := Link{Code: code, Target: target, ExpiresAt: expiresAt}
	if err := e.DB.Create(&link).Error; err != nil {
		c.JSON(500, gin.H{"error": "db error"})
		return
	}
	c.JSON(http.StatusCreated, linkResp{Code: link.Code, ShortURL: e.shortURL(link.Code), Target: link.Target, Clicks: link.Clicks, ExpiresAt: link.ExpiresAt, CreatedAt: link.CreatedAt})
}

func (e *Env) ListLinks(c *gin.Context) {
	var links []Link
	limit := 100
	if l := c.Query("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 && v <= 500 {
			limit = v
		}
	}
	q := strings.TrimSpace(c.Query("q"))
	dbq := e.DB.Model(&Link{})
	if q != "" {
		like := "%" + q + "%"
		dbq = dbq.Where("code LIKE ? OR target LIKE ?", like, like)
	}
	if err := dbq.Order("created_at desc").Limit(limit).Find(&links).Error; err != nil {
		c.JSON(500, gin.H{"error": "db_error"})
		return
	}
	resp := make([]linkResp, len(links))
	for i, l := range links {
		resp[i] = linkResp{Code: l.Code, ShortURL: e.shortURL(l.Code), Target: l.Target, Clicks: l.Clicks, ExpiresAt: l.ExpiresAt, CreatedAt: l.CreatedAt}
	}
	c.JSON(200, resp)
}

func (e *Env) GetLink(c *gin.Context) {
	code := c.Param("code")
	var l Link
	if err := e.DB.Where("code = ?", code).First(&l).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(404, gin.H{"error": "not_found"})
			return
		}
		c.JSON(500, gin.H{"error": "db_error"})
		return
	}
	c.JSON(200, linkResp{Code: l.Code, ShortURL: e.shortURL(l.Code), Target: l.Target, Clicks: l.Clicks, ExpiresAt: l.ExpiresAt, CreatedAt: l.CreatedAt})
}

func (e *Env) Redirect(c *gin.Context) {
	code := c.Param("code")
	var l Link
	if err := e.DB.Where("code = ?", code).First(&l).Error; err != nil {
		c.JSON(404, gin.H{"error": "not_found"})
		return
	}
	if l.ExpiresAt != nil && time.Now().After(*l.ExpiresAt) {
		c.JSON(410, gin.H{"error": "expired"})
		return
	}
	e.DB.Model(&l).UpdateColumn("clicks", gorm.Expr("clicks + 1"))
	// store click
	ip := c.ClientIP()
	h := sha256.Sum256([]byte(ip))
	cl := Click{LinkID: l.ID, IPHash: hex.EncodeToString(h[:8]), UserAgent: c.GetHeader("User-Agent"), Referrer: c.Request.Referer()}
	e.DB.Create(&cl)
	c.Redirect(302, l.Target)
}

type updateReq struct {
	Target  *string `json:"target" validate:"omitempty,url"`
	Expires *int64  `json:"expiresInSeconds" validate:"omitempty,min=60,max=31536000"`
}

func (e *Env) UpdateLink(c *gin.Context) {
	code := c.Param("code")
	var l Link
	if err := e.DB.Where("code = ?", code).First(&l).Error; err != nil {
		c.JSON(404, gin.H{"error": "not_found"})
		return
	}
	var req updateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "invalid json"})
		return
	}
	if err := e.V.Struct(req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	updates := map[string]any{}
	if req.Target != nil {
		t := *req.Target
		if !strings.HasPrefix(strings.ToLower(t), "http://") && !strings.HasPrefix(strings.ToLower(t), "https://") {
			t = "https://" + t
		}
		updates["target"] = t
	}
	if req.Expires != nil {
		v := time.Now().Add(time.Duration(*req.Expires) * time.Second)
		updates["expires_at"] = &v
	}
	if len(updates) == 0 {
		c.JSON(400, gin.H{"error": "no_fields"})
		return
	}
	if err := e.DB.Model(&l).Updates(updates).Error; err != nil {
		c.JSON(500, gin.H{"error": "db_error"})
		return
	}
	e.DB.First(&l, l.ID)
	c.JSON(200, linkResp{Code: l.Code, ShortURL: e.shortURL(l.Code), Target: l.Target, Clicks: l.Clicks, ExpiresAt: l.ExpiresAt, CreatedAt: l.CreatedAt})
}

func (e *Env) DeleteLink(c *gin.Context) {
	code := c.Param("code")
	if err := e.DB.Where("code = ?", code).Delete(&Link{}).Error; err != nil {
		c.JSON(500, gin.H{"error": "db_error"})
		return
	}
	c.Status(204)
}

type kv struct {
	Key   string `json:"key"`
	Value int64  `json:"value"`
}
type timeBucket struct {
	Ts    string `json:"ts"`
	Count int64  `json:"count"`
}
type statsResp struct {
	Code        string       `json:"code"`
	TotalClicks int64        `json:"totalClicks"`
	Last24h     int64        `json:"last24h"`
	Last7d      int64        `json:"last7d"`
	Referrers   []kv         `json:"referrers"`
	Hours       []timeBucket `json:"hours"`
}

func (e *Env) LinkStats(c *gin.Context) {
	code := c.Param("code")
	var l Link
	if err := e.DB.Where("code = ?", code).First(&l).Error; err != nil {
		c.JSON(404, gin.H{"error": "not_found"})
		return
	}
	now := time.Now()
	var total, last24, last7 int64
	e.DB.Model(&Click{}).Where("link_id = ?", l.ID).Count(&total)
	e.DB.Model(&Click{}).Where("link_id = ? AND created_at >= ?", l.ID, now.Add(-24*time.Hour)).Count(&last24)
	e.DB.Model(&Click{}).Where("link_id = ? AND created_at >= ?", l.ID, now.Add(-7*24*time.Hour)).Count(&last7)

	var refRows []struct {
		Referrer sql.NullString
		C        int64
	}
	e.DB.Model(&Click{}).Select("referrer, COUNT(*) as c").Where("link_id = ? AND referrer <> ''", l.ID).Group("referrer").Order("c desc").Limit(10).Scan(&refRows)
	refs := make([]kv, 0, len(refRows))
	for _, r := range refRows {
		refs = append(refs, kv{Key: r.Referrer.String, Value: r.C})
	}

	var hourRows []struct {
		H string
		C int64
	}
	e.DB.Model(&Click{}).Select("strftime('%Y-%m-%dT%H:00:00Z', created_at) as h, COUNT(*) as c").Where("link_id = ? AND created_at >= ?", l.ID, now.Add(-24*time.Hour)).Group("h").Scan(&hourRows)
	hours := make([]timeBucket, 0, 24)
	for i := 23; i >= 0; i-- {
		t := now.Add(-time.Duration(i) * time.Hour).Truncate(time.Hour).UTC()
		hours = append(hours, timeBucket{Ts: t.Format(time.RFC3339), Count: 0})
	}
	idx := make(map[string]int)
	for i, h := range hours {
		idx[h.Ts] = i
	}
	for _, r := range hourRows {
		if i, ok := idx[r.H]; ok {
			hours[i].Count = r.C
		}
	}

	c.JSON(200, statsResp{Code: l.Code, TotalClicks: total, Last24h: last24, Last7d: last7, Referrers: refs, Hours: hours})
}

func (e *Env) LinkClicks(c *gin.Context) {
	code := c.Param("code")
	var l Link
	if err := e.DB.Where("code = ?", code).First(&l).Error; err != nil {
		c.JSON(404, gin.H{"error": "not_found"})
		return
	}
	var recent []Click
	if err := e.DB.Where("link_id = ?", l.ID).Order("created_at desc").Limit(50).Find(&recent).Error; err != nil {
		c.JSON(500, gin.H{"error": "db_error"})
		return
	}
	type clickRow struct {
		CreatedAt time.Time `json:"createdAt"`
		Referrer  string    `json:"referrer"`
		UserAgent string    `json:"userAgent"`
	}
	rows := make([]clickRow, len(recent))
	for i, c2 := range recent {
		rows[i] = clickRow{CreatedAt: c2.CreatedAt, Referrer: c2.Referrer, UserAgent: c2.UserAgent}
	}
	c.JSON(200, gin.H{"code": l.Code, "clicks": rows})
}
