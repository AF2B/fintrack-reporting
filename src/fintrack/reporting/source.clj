(ns fintrack.reporting.source
  "Asks the other services what a person has, in the part that a report uses.
   The numbers come ready: a report never calculates them again.

   A code that nobody knows, such as a new status of a goal, makes the whole
   answer unreadable: a report never shows a guess."
  (:require
   [fintrack.result :as result]
   [fintrack.service.client :as client]
   [fintrack.service.fields :as fields]
   [fintrack.service.problem :as problem]
   [integrant.core :as ig]))

(def ^:private time-limit-ms 10000)

(def ^:private unavailable
  (problem/problem 502 "service_unavailable" "A service does not answer"))

;; Reading

(def ^:private summary
  (fields/part {:income-cents     (fields/required fields/integer)
                :expense-cents    (fields/required fields/integer)
                :balance-cents    (fields/required fields/integer)
                :spending-rate-bp (fields/required fields/integer)}))

(def ^:private spending
  (fields/many
   (fields/part {:category    (fields/required fields/category)
                 :total-cents (fields/required fields/integer)
                 :share-bp    (fields/required fields/integer)})))

(def ^:private entries
  (fields/many
   (fields/part {:description  (fields/required fields/text)
                 :category     (fields/required fields/category)
                 :direction    (fields/required fields/direction)
                 :amount-cents (fields/required fields/integer)
                 :date         (fields/required fields/date)})))

(def ^:private month-of-entries
  (fields/part {:closed?      (fields/required fields/truth)
                :transactions (fields/required entries)
                :summary      (fields/required summary)
                :spending     (fields/required spending)}))

(def ^:private archived-months
  (fields/many
   (fields/part {:month             (fields/required fields/month)
                 :summary           (fields/required summary)
                 :accumulated-cents (fields/required fields/integer)})))

(def ^:private whole-history
  (fields/part {:months   (fields/required archived-months)
                :summary  (fields/required summary)
                :spending (fields/required spending)
                :count    (fields/required fields/integer)}))

(def ^:private categories
  (fields/many
   (fields/part {:id    (fields/required fields/category)
                 :label (fields/required fields/text)})))

(def ^:private kind
  (fields/reading {"reserva"      :reserve
                   "compra"       :purchase
                   "divida"       :debt
                   "investimento" :investment}))

(def ^:private status
  (fields/reading {"completed"   :completed
                   "overdue"     :overdue
                   "at_risk"     :at-risk
                   "attention"   :needs-attention
                   "in_progress" :in-progress}))

(def ^:private goal-list
  (fields/part
   {:goals
    (fields/required
     (fields/many
      (fields/part {:name         (fields/required fields/text)
                    :kind         (fields/required kind)
                    :target-cents (fields/required fields/integer)
                    :saved-cents  (fields/required fields/integer)
                    :deadline     (fields/optional fields/month)
                    :progress-bp  (fields/required fields/integer)
                    :status       (fields/required status)})))}))

;; Asking

(defn- fetch
  "Asks a service in the name of who made the request."
  [service
   request
   about
   reader]
  (client/fetch service
                (merge (select-keys request [:owner :request-id]) about)
                reader))

(defn labels
  "Returns the name of each category of a person, or the failure. The ones that
   were removed are there too.
   - source: the other services
   - request: the request, which tells who asks"
  [source request]
  (result/attempt [known (fetch (:ledger source)
                                request
                                {:path "/categories"}
                                categories)]
    (into {} (map (juxt :id :label)) known)))

(defn month
  "Returns what the ledger has about a month, or the failure.
   - source: the other services
   - request: the request, which tells who asks
   - wanted: the month"
  [source
   request
   wanted]
  (fetch (:ledger source)
         request
         {:path "/transactions" :query [["month" wanted]]}
         month-of-entries))

(defn history
  "Returns the comparison between the months that a person archived, the oldest
   first, or the failure.
   - source: the other services
   - request: the request, which tells who asks"
  [source request]
  (fetch (:ledger source) request {:path "/archives"} whole-history))

(defn archived
  "Returns every entry of the history, or the failure.
   - source: the other services
   - request: the request, which tells who asks"
  [source request]
  (fetch (:ledger source) request {:path "/archives/transactions"} entries))

(defn goals
  "Returns every goal as it is today, or the failure.
   - source: the other services
   - request: the request, which tells who asks"
  [source request]
  (result/attempt [answer (fetch (:goals source)
                                 request
                                 {:path "/goals"}
                                 goal-list)]
    (:goals answer)))

;; The component

(defn- reach
  [address]
  (client/create {:address       address
                  :time-limit-ms time-limit-ms
                  :on-failure    unavailable}))

(defmethod ig/init-key :fintrack.reporting/source
  [_ addresses]
  (update-vals addresses reach))

(defmethod ig/halt-key! :fintrack.reporting/source
  [_ source]
  (run! client/close! (vals source)))
