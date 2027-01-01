// Command agents is the Go HTTP process on the Docker network.
// Public: / and /site*. Desk: /admin*. n8n-only: /departments/* and /internal/v1/*.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/samuel/ai-workers/agents/internal/acadchat"
	"github.com/samuel/ai-workers/agents/internal/admin"
	"github.com/samuel/ai-workers/agents/internal/contract"
	"github.com/samuel/ai-workers/agents/internal/departments/community"
	"github.com/samuel/ai-workers/agents/internal/departments/crm"
	"github.com/samuel/ai-workers/agents/internal/departments/delivery"
	"github.com/samuel/ai-workers/agents/internal/departments/files"
	"github.com/samuel/ai-workers/agents/internal/departments/growth"
	"github.com/samuel/ai-workers/agents/internal/departments/hr"
	"github.com/samuel/ai-workers/agents/internal/departments/internalops"
	"github.com/samuel/ai-workers/agents/internal/departments/legal"
	"github.com/samuel/ai-workers/agents/internal/departments/productdev"
	"github.com/samuel/ai-workers/agents/internal/departments/social"
	"github.com/samuel/ai-workers/agents/internal/llm"
	"github.com/samuel/ai-workers/agents/internal/lms"
	"github.com/samuel/ai-workers/agents/internal/opschat"
)

func main() {
	addr := listenAddr()
	textCfg, visionCfg := llm.ConfigsFromEnv()
	textCfg.Timeout = 120 * time.Second
	visionCfg.Timeout = 120 * time.Second
	stack, completerErr := llm.NewStack(textCfg, visionCfg)
	completer := stack.Completer
	if completerErr != nil {
		log.Printf("llm disabled until env is set: %v", completerErr)
	} else if stack.VisionModel != "" {
		log.Printf("llm text=%s/%s vision=%s", stack.Provider, stack.Model, stack.VisionModel)
	} else {
		log.Printf("llm text=%s/%s (no vision)", stack.Provider, stack.Model)
	}

	mux := http.NewServeMux()
	admin.RegisterPublic(mux)
	var adminReady bool
	var desk *admin.Server
	opsBot := opschat.NewBot(os.Getenv("TELEGRAM_OPS_BOT_TOKEN"), os.Getenv("TELEGRAM_OPS_WEBHOOK_SECRET"))
	acadSecret := strings.TrimSpace(os.Getenv("TELEGRAM_ACADEMY_WEBHOOK_SECRET"))
	if acadSecret == "" {
		acadSecret = acadchat.DefaultWebhookSecret
	}
	acadBot := opschat.NewBot(os.Getenv("TELEGRAM_ACADEMY_BOT_TOKEN"), acadSecret)
	if dsn := strings.TrimSpace(os.Getenv("ADMIN_DATABASE_URL")); dsn != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		store, err := admin.Open(ctx, dsn)
		cancel()
		if err != nil {
			log.Printf("admin db: %v", err)
			admin.RegisterUnavailable(mux)
		} else {
			seedCtx, seedCancel := context.WithTimeout(context.Background(), 8*time.Second)
			if err := store.Seed(seedCtx, os.Getenv("ADMIN_BOOTSTRAP_NAME"), os.Getenv("ADMIN_BOOTSTRAP_PHONE"), os.Getenv("ADMIN_BOOTSTRAP_EMAIL"), os.Getenv("ADMIN_BOOTSTRAP_PASSWORD")); err != nil {
				log.Printf("admin seed: %v", err)
			}
			seedCancel()
			desk, err = admin.New(store, os.Getenv("INTERNAL_API_TOKEN"))
			if err != nil {
				log.Printf("admin ui: %v", err)
				store.Close()
				admin.RegisterUnavailable(mux)
			} else {
				call := func(fn func(context.Context, llm.Completer, contract.Request) (contract.Response, error)) admin.PlaceFunc {
					return func(ctx context.Context, req contract.Request) (contract.Response, error) {
						if completerErr != nil || completer == nil {
							return contract.Fail("LLM is not configured"), completerErr
						}
						return fn(ctx, completer, req)
					}
				}
				desk.WithPlacer(call(productdev.Handle))
				desk.WithLegal(call(legal.Handle))
				desk.WithHR(call(hr.Handle))
				desk.WithWorker("accounts", call(internalops.HandleAccounts))
				desk.WithWorker("internal-ops", call(internalops.Handle))
				desk.WithWorker("growth", call(growth.Handle))
				desk.WithWorker("community", call(community.Handle))
				desk.WithWorker("crm", call(crm.Handle))
				desk.WithWorker("delivery", call(delivery.Handle))
				desk.WithWorker("files", call(files.Handle))
				desk.WithWorker("social", call(social.Handle))
				desk.WithImageGen(llm.ImageGenFromEnv())
				desk.WithGuide(completer)
				desk.WithOpsTelegram(opsBot)
				desk.WithAcademyTelegram(acadBot)
				desk.WithLMS(lms.NewClient(os.Getenv("LMS_API_BASE")))
				desk.WithN8n(os.Getenv("N8N_BASE_URL"), os.Getenv("INTERNAL_API_TOKEN"))
				desk.Register(mux)
				adminReady = true
				log.Printf("admin desk enabled")
			}
		}
	} else {
		admin.RegisterUnavailable(mux)
	}

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"status":       "ok",
			"llm_ready":    completerErr == nil,
			"llm_provider": string(stack.Provider),
			"llm_model":    stack.Model,
			"vision_model": stack.VisionModel,
			"vision_ready": stack.VisionModel != "",
			"admin_ready":  adminReady,
			"departments":  []string{"internal-ops", "accounts", "growth", "product-dev", "community", "crm", "legal", "delivery", "files", "social"},
		})
	})
	internalTok := strings.TrimSpace(os.Getenv("INTERNAL_API_TOKEN"))
	if internalTok == "" {
		log.Printf("INTERNAL_API_TOKEN is empty: POST /departments and /internal/v1 will 401")
	}
	mux.HandleFunc("POST /departments/internal-ops", departmentHandler(completer, completerErr, "internal-ops", internalops.Handle, desk, internalTok))
	mux.HandleFunc("POST /departments/accounts", departmentHandler(completer, completerErr, "accounts", internalops.HandleAccounts, desk, internalTok))
	mux.HandleFunc("POST /departments/growth", departmentHandler(completer, completerErr, "growth", growth.Handle, desk, internalTok))
	mux.HandleFunc("POST /departments/product-dev", departmentHandler(completer, completerErr, "product-dev", productdev.Handle, desk, internalTok))
	mux.HandleFunc("POST /departments/community", departmentHandler(completer, completerErr, "community", community.Handle, desk, internalTok))
	mux.HandleFunc("POST /departments/crm", departmentHandler(completer, completerErr, "crm", crm.Handle, desk, internalTok))
	mux.HandleFunc("POST /departments/legal", departmentHandler(completer, completerErr, "legal", legal.Handle, desk, internalTok))
	mux.HandleFunc("POST /departments/delivery", departmentHandler(completer, completerErr, "delivery", delivery.Handle, desk, internalTok))
	mux.HandleFunc("POST /departments/files", departmentHandler(completer, completerErr, "files", files.Handle, desk, internalTok))
	mux.HandleFunc("POST /departments/social", departmentHandler(completer, completerErr, "social", social.Handle, desk, internalTok))
	mux.HandleFunc("POST /departments/hr", departmentHandler(completer, completerErr, "hr", hr.Handle, desk, internalTok))

	srv := &http.Server{
		Addr:              addr,
		Handler:           withLogging(mux),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      130 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 16,
	}
	log.Printf("agents listening on %s", addr)
	go bindOpsTelegram(opsBot)
	go bindAcademyTelegram(acadBot)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func bindOpsTelegram(bot *opschat.Bot) {
	if bot == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := bot.SetWebhook(ctx, os.Getenv("TELEGRAM_OPS_WEBHOOK_URL")); err != nil {
		log.Printf("telegram setWebhook: %v", err)
		return
	}
	log.Printf("telegram ops webhook bound")
}

func bindAcademyTelegram(bot *opschat.Bot) {
	if bot == nil {
		log.Printf("academy telegram skipped: TELEGRAM_ACADEMY_BOT_TOKEN is empty")
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	url := os.Getenv("TELEGRAM_ACADEMY_WEBHOOK_URL")
	if strings.TrimSpace(url) == "" {
		url = acadchat.DefaultWebhookURL
	}
	if err := bot.SetWebhook(ctx, url); err != nil {
		log.Printf("academy telegram setWebhook: %v", err)
		return
	}
	log.Printf("telegram academy webhook bound")
}

// departmentHandler is POST /departments/{name}. n8n is the only caller. Body is contract.Request.
// Same X-Internal-Token as /internal/v1 — Caddy not publishing the path is not enough.
func departmentHandler(c llm.Completer, initErr error, dept string, fn func(context.Context, llm.Completer, contract.Request) (contract.Response, error), desk *admin.Server, internalTok string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !admin.InternalTokenOK(admin.InternalRequestToken(r), internalTok) {
			writeJSON(w, http.StatusUnauthorized, contract.Fail("unauthorized"))
			return
		}
		if initErr != nil || c == nil {
			writeJSON(w, http.StatusServiceUnavailable, contract.Fail("LLM is not configured: "+errString(initErr)))
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 16<<20)
		var req contract.Request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, contract.Fail("invalid JSON: "+err.Error()))
			return
		}
		req.TaskDescription = strings.TrimSpace(req.TaskDescription)
		if req.TaskDescription == "" {
			writeJSON(w, http.StatusBadRequest, contract.Fail("task_description is required"))
			return
		}
		if dept == "delivery" && desk != nil {
			req = desk.EnrichDelivery(r.Context(), req)
		}
		if dept == "files" && desk != nil {
			req = desk.EnrichFiles(r.Context(), req)
		}
		if dept == "product-dev" && desk != nil {
			req = desk.EnrichProduct(r.Context(), req)
		}
		if dept == "growth" && desk != nil {
			req = desk.EnrichGrowth(r.Context(), req)
		}
		if dept == "community" && desk != nil {
			req = desk.EnrichCommunity(r.Context(), req)
		}
		if dept == "social" && desk != nil {
			req = desk.EnrichSocial(r.Context(), req)
		}
		resp, err := fn(r.Context(), c, req)
		contract.AttachChatID(&resp, req)
		if err != nil {
			log.Printf("department error: %v", err)
			if resp.Status == "" {
				resp = contract.Fail(err.Error())
			}
			writeJSON(w, http.StatusBadGateway, resp)
			return
		}
		if desk != nil {
			desk.FileInboundJob(r.Context(), dept, req, resp)
		}
		writeJSON(w, http.StatusOK, resp)
	}
}

func errString(err error) string {
	if err == nil {
		return "unknown"
	}
	return err.Error()
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write json: %v", err)
	}
}

func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start).Truncate(time.Millisecond))
	})
}

func listenAddr() string {
	if p := os.Getenv("PORT"); p != "" {
		if strings.Contains(p, ":") {
			return p
		}
		return ":" + p
	}
	return ":8000"
}
