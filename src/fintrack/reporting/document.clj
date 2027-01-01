(ns fintrack.reporting.document
  "Decides what a report says, with every text ready for a person to read. A
   document is a map that the template draws:
   - :title, :subtitle and :generated-on
   - :figures, the numbers that open the report
   - :flow, income against expense, and :categories, both as lines of a chart of
     bars. The :length of a bar is the part of the longest one, and its :share
     is nil when it means nothing
   - :expenses, the largest ones
   - :months or :goals, what only one of the reports has: the other one is nil"
  (:require
   [fintrack.money :as money])
  (:import
   (java.time LocalDate YearMonth)))

(set! *warn-on-reflection* true)

(def ^:private shown-categories 5)
(def ^:private shown-expenses 10)
(def ^:private points-per-tenth 10)

(def ^:private income-label "Entradas")
(def ^:private expense-label "Saídas")
(def ^:private no-value "—")
(def ^:private no-label "Categoria removida")

(def ^:private month-names
  ["janeiro" "fevereiro" "março" "abril" "maio" "junho" "julho" "agosto"
   "setembro" "outubro" "novembro" "dezembro"])

(def ^:private kind-labels
  {:reserve    "Reserva"
   :purchase   "Compra"
   :debt       "Quitar dívida"
   :investment "Investimento"})

(def ^:private statuses
  "How each status is told. Only a goal that is late is an error."
  {:completed       {:status "Concluída" :tone "good"}
   :overdue         {:status "Atrasada" :tone "bad"}
   :at-risk         {:status "Em risco" :tone "neutral"}
   :needs-attention {:status "Atenção" :tone "neutral"}
   :in-progress     {:status "Em andamento" :tone "neutral"}})

;; Texts

(defn- day-label
  "Writes a day such as 15/04/2026."
  [^LocalDate date]
  (format "%02d/%02d/%d"
          (.getDayOfMonth date)
          (.getMonthValue date)
          (.getYear date)))

(defn- month-label
  "Writes a month such as março de 2026."
  [^YearMonth month]
  (str (month-names (dec (.getMonthValue month))) " de " (.getYear month)))

(defn- short-month
  "Writes a month such as 03/2026."
  [^YearMonth month]
  (format "%02d/%d" (.getMonthValue month) (.getYear month)))

(defn- share-label
  "Writes a proportion with one decimal, such as 12,3%."
  [points]
  (let [tenths (quot (+ points (quot points-per-tenth 2)) points-per-tenth)]
    (str (quot tenths 10) "," (rem tenths 10) "%")))

(defn- count-label
  [entries]
  (if (= 1 entries)
    "1 lançamento"
    (str entries " lançamentos")))

(defn- label-of
  [labels category]
  (get labels category no-label))

;; Parts

(defn- figures
  [{:keys [income-cents expense-cents balance-cents spending-rate-bp]}]
  [{:label income-label :value (money/render income-cents)}
   {:label expense-label :value (money/render expense-cents)}
   {:label "Saldo" :value (money/render balance-cents)}
   ;; Without an income there is nothing to compare with.
   {:label "Renda gasta" :value (if (zero? income-cents)
                                  no-value
                                  (share-label spending-rate-bp))}])

(defn- flow
  [{:keys [income-cents expense-cents]}]
  (let [longest (max income-cents expense-cents)]
    (if (zero? longest)
      []
      (for [[label amount] [[income-label income-cents]
                            [expense-label expense-cents]]]
        {:label  label
         :value  (money/render amount)
         :share  nil
         :length (money/share amount longest)}))))

(defn- largest-categories
  [labels spending]
  (let [largest (take shown-categories (sort-by (comp - :total-cents) spending))
        longest (transduce (map :total-cents) max 0 largest)]
    (for [{:keys [category total-cents share-bp]} largest]
      {:label  (label-of labels category)
       :value  (money/render total-cents)
       :share  (share-label share-bp)
       :length (money/share total-cents longest)})))

(defn- largest-expenses
  "Entries of the same amount stay in the order of the ledger."
  [labels entries]
  (->> entries
       (filter #(= :expense (:direction %)))
       (sort-by (comp - :amount-cents))
       (take shown-expenses)
       (map (fn [{:keys [date description category amount-cents]}]
              {:date        (day-label date)
               :description description
               :category    (label-of labels category)
               :amount      (money/render amount-cents)}))))

(defn- month-line
  [{:keys [month summary accumulated-cents]}]
  {:month       (month-label month)
   :income      (money/render (:income-cents summary))
   :expense     (money/render (:expense-cents summary))
   :balance     (money/render (:balance-cents summary))
   :accumulated (money/render accumulated-cents)})

(defn- goal-line
  [{:keys [kind deadline saved-cents target-cents progress-bp status] :as goal}]
  (merge (statuses status)
         {:name     (:name goal)
          :kind     (kind-labels kind)
          :deadline (if deadline (short-month deadline) no-value)
          :saved    (money/render saved-cents)
          :target   (money/render target-cents)
          :progress (share-label progress-bp)}))

(defn- report
  "Returns what both reports have."
  [today
   labels
   {:keys [summary spending entries]}]
  {:generated-on (day-label today)
   :figures      (figures summary)
   :flow         (flow summary)
   :categories   (largest-categories labels spending)
   :expenses     (largest-expenses labels entries)
   :months       nil
   :goals        nil})

;; Reports

(defn of-month
  "Returns the report of a month.
   - today: the day that the report carries
   - labels: a map from each category to its name
   - month: the month
   - content: what the ledger has about it
   - goals: every goal, as it is today"
  [today
   labels
   month
   content
   goals]
  (let [{:keys [closed? transactions]} content]
    (assoc (report today labels (assoc content :entries transactions))
           :title    (str "Relatório de " (month-label month))
           :subtitle (str (if closed? "Mês fechado" "Mês aberto")
                          " · "
                          (count-label (count transactions)))
           :goals    (map goal-line goals))))

(defn of-history
  "Returns the report of everything that was archived.
   - today: the day that the report carries
   - labels: a map from each category to its name
   - history: the comparison between the months
   - entries: every archived entry"
  [today
   labels
   history
   entries]
  (assoc (report today labels (assoc history :entries entries))
         :title    "Relatório do histórico"
         :subtitle (str "Meses fechados e arquivos importados · "
                        (count-label (:count history)))
         :months   (map month-line (:months history))))
