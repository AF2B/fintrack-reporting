(ns fintrack.reporting.sample
  "A person with more of everything than a report shows. Nobody here is real."
  (:require
   [fintrack.calendar :as calendar]
   [fintrack.category :as category]))

(def today
  "The day of every report."
  (calendar/parse-date "2026-04-15"))

(def march
  "The month of the reports."
  (calendar/parse-month "2026-03"))

(def labels
  "The names of the categories. The second one has none: somebody removed it."
  (let [known (into {} (map (juxt :id :label)) category/builtins)]
    (dissoc known (:id (second category/builtins)))))

(def empty-month
  "A month without anything."
  {:closed?      false
   :transactions []
   :summary      {:income-cents     0
                  :expense-cents    0
                  :balance-cents    0
                  :spending-rate-bp 0}
   :spending     []})

(defn- entry
  [description direction amount]
  {:description  description
   :category     category/other
   :direction    direction
   :amount-cents amount
   :date         (calendar/parse-date "2026-03-10")})

(def busy-month
  "A month with more than a report shows."
  {:closed?      true
   :transactions (into [(entry "Salário" :income 100000)]
                       (map #(entry (str "Compra #" %
                                         " com $texto$ *solto*")
                                    :expense
                                    %))
                       (range 1 13))
   :summary      {:income-cents     100000
                  :expense-cents    123456
                  :balance-cents    -23456
                  :spending-rate-bp 12346}
   :spending     (map-indexed (fn [place {:keys [id]}]
                                {:category    id
                                 :total-cents (quot 50000 (inc place))
                                 :share-bp    1000})
                              (take 6 category/builtins))})

(defn same-amounts
  "Returns a month with entries of the same amount.
   - descriptions: what each one is"
  [descriptions]
  (assoc busy-month
         :transactions
         (map #(entry % :expense 0) descriptions)))

(def goals
  "One goal in each status."
  (mapv (fn [status kind]
          {:name         "Meta"
           :kind         kind
           :target-cents 1000000
           :saved-cents  250000
           :deadline     (when (not= :completed status)
                           (calendar/parse-month "2026-12"))
           :progress-bp  2500
           :status       status})
        [:completed :overdue :at-risk :needs-attention :in-progress]
        (cycle [:reserve :purchase :debt :investment])))

(def history
  "Two months side by side."
  {:months   [{:month             (calendar/parse-month "2026-02")
               :summary           {:income-cents     50000
                                   :expense-cents    0
                                   :balance-cents    50000
                                   :spending-rate-bp 0}
               :accumulated-cents 50000}
              {:month             march
               :summary           (:summary busy-month)
               :accumulated-cents 26544}]
   :summary  (:summary busy-month)
   :spending (:spending busy-month)
   :count    14})

(def empty-history
  "A history without anything."
  {:months [] :summary (:summary empty-month) :spending [] :count 0})
