(ns fintrack.reporting.service-test
  "The service with the real Typst, and with other services that always answer
   the same. It needs Typst, which `make bin/typst` brings."
  (:require
   [borba.railway :as railway]
   [clojure.string :as str]
   [clojure.test :refer [are deftest is]]
   [fintrack.category :as category]
   [fintrack.reporting.sample :as sample]
   [fintrack.service.json :as json]
   [fintrack.service.testing :as testing])
  (:import
   (com.sun.net.httpserver HttpExchange HttpHandler HttpServer)
   (java.net InetSocketAddress)
   (java.time Clock Instant ZoneOffset)))

(set! *warn-on-reflection* true)

(def ^:private fixed-clock
  (Clock/fixed (Instant/parse (str sample/today "T12:00:00Z")) ZoneOffset/UTC))

(def ^:private cents 12345)

(def ^:private entry
  {:id           1
   :description  "Mercado"
   :category     "alimentacao"
   :direction    :expense
   :amount-cents cents
   :date         sample/today})

(def ^:private summary
  {:income-cents     cents
   :expense-cents    cents
   :balance-cents    0
   :spending-rate-bp 10000
   :something-new    true})

(def ^:private spending
  [{:category "alimentacao" :total-cents cents :share-bp 10000}])

(defn- answers
  "Returns what the ledger and the goals tell, with a goal in a status."
  [status]
  {"/transactions"          {:closed       true
                             :transactions [entry]
                             :summary      summary
                             :spending     spending}
   "/archives"              {:months   [{:month             sample/march
                                         :summary           summary
                                         :accumulated-cents cents}]
                             :summary  summary
                             :spending spending
                             :count    1}
   "/archives/transactions" [entry]
   "/categories"            category/builtins
   "/goals"                 {:goals [{:name         "Viagem"
                                      :kind         "reserva"
                                      :target-cents cents
                                      :saved-cents  cents
                                      :deadline     nil
                                      :progress-bp  10000
                                      :status       status}]}})

(defn- start-others
  "Starts a server that answers by the path, and returns it."
  ^HttpServer [by-path]
  (doto (HttpServer/create (InetSocketAddress. "127.0.0.1" 0) 0)
    (.createContext
     "/"
     (reify HttpHandler
       (handle [_ exchange]
         (let [answer  (by-path (.getPath (.getRequestURI exchange)))
               content (json/write answer)]
           (.sendResponseHeaders exchange
                                 (if answer 200 404)
                                 (count content))
           (with-open [out (.getResponseBody ^HttpExchange exchange)]
             (.write out content))))))
    (.start)))

(defn- asking
  "Runs a scenario, a function of somebody, with one program in the place of the
   other services."
  [{:keys [others components]} scenario]
  (let [server  (start-others others)
        address (str "http://127.0.0.1:" (.getPort (.getAddress server)))]
    (try
      (testing/serving
       {:source      "fintrack/reporting/config.edn"
        :environment {"LEDGER_URL" address "GOALS_URL" address}
        :change      #(update-in % [:ig/system :service/components]
                                 merge
                                 {:clock fixed-clock}
                                 components)}
       (fn [{:keys [address]}]
         (scenario (testing/new-person address))))
      (finally
        (.stop server 0)))))

(deftest a-report-is-a-file
  (asking {:others (answers "in_progress")}
          (fn [person]
            (are [path file-name]
                 (let [{:keys [status headers] :as reply}
                       (testing/ask person :get path)]
                   (and (= 200 status)
                        (= "application/pdf" (headers "content-type"))
                        (= (str "attachment; filename=\"" file-name "\"")
                           (headers "content-disposition"))
                        (str/starts-with? (testing/text reply) "%PDF-")))
              "/reports/months/2026-03" "fintrack-2026-03.pdf"
              "/reports/history"        "fintrack-historico.pdf"))))

(deftest a-status-that-nobody-knows-is-not-guessed
  (asking {:others (answers "paused")}
          (fn [person]
            (is (= [502 "service_unavailable"]
                   (testing/refusal
                    (testing/ask person :get "/reports/months/2026-03")))))))

(deftest a-service-that-does-not-answer
  (asking {:others {}}
          (fn [person]
            (is (= [502 "service_unavailable"]
                   (testing/refusal
                    (testing/ask person :get "/reports/history"))))
            (is (= 404
                   (:status
                    (testing/ask person :get "/reports/months/2026-13")))
                "a month that does not exist"))))

(deftest a-document-that-is-not-drawn
  (are [failure refusal]
       (asking {:others     (answers "completed")
                :components {:compiler {:pdf (constantly failure)}}}
               (fn [person]
                 (= refusal
                    (testing/refusal
                     (testing/ask person :get "/reports/history")))))
    (railway/failure :busy)     [503 "unavailable"]
    (railway/failure :too-slow) [500 "internal_error"]))
