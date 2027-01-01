(ns fintrack.reporting.document-test
  (:require
   [clojure.test :refer [deftest is]]
   [fintrack.reporting.document :as document]
   [fintrack.reporting.sample :as sample]))

(defn- report-of
  [content]
  (document/of-month sample/today
                     sample/labels
                     sample/march
                     content
                     sample/goals))

(deftest the-numbers-of-a-month
  (let [{:keys [flow] :as report} (report-of sample/busy-month)]
    (is (= {:title        "Relatório de março de 2026"
            :subtitle     "Mês fechado · 13 lançamentos"
            :generated-on "15/04/2026"
            :months       nil
            :figures      [{:label "Entradas" :value "R$ 1.000,00"}
                           {:label "Saídas" :value "R$ 1.234,56"}
                           {:label "Saldo" :value "-R$ 234,56"}
                           {:label "Renda gasta" :value "123,5%"}]}
           (select-keys report
                        [:title :subtitle :generated-on :months :figures])))
    (is (= [8100 10000] (map :length flow)))))

(deftest only-the-largest-categories-and-expenses
  (let [{:keys [categories expenses]} (report-of sample/busy-month)]
    (is (= 5 (count categories)))
    (is (= ["Moradia" "Categoria removida"] (map :label (take 2 categories))))
    (is (= 10 (count expenses)))
    (is (= "R$ 0,12" (:amount (first expenses))))
    (is (= "R$ 0,03" (:amount (last expenses))))))

(deftest a-month-without-entries
  (let [{:keys [subtitle flow figures]} (report-of sample/empty-month)]
    (is (= "Mês aberto · 0 lançamentos" subtitle))
    (is (= [] flow))
    (is (= {:label "Renda gasta" :value "—"} (last figures)))))

(deftest goals-with-the-color-of-their-status
  (let [{:keys [goals]} (report-of sample/empty-month)]
    (is (= ["good" "bad" "neutral" "neutral" "neutral"] (map :tone goals)))
    (is (= "—" (:deadline (first goals))))
    (is (= {:name     "Meta"
            :kind     "Compra"
            :deadline "12/2026"
            :saved    "R$ 2.500,00"
            :target   "R$ 10.000,00"
            :progress "25,0%"
            :status   "Atrasada"
            :tone     "bad"}
           (second goals)))))

(deftest the-history-month-by-month
  (let [{:keys [subtitle months goals]}
        (document/of-history sample/today
                             sample/labels
                             sample/history
                             (:transactions sample/busy-month))]
    (is (= "Meses fechados e arquivos importados · 14 lançamentos" subtitle))
    (is (nil? goals) "the history says nothing about goals")
    (is (= {:month       "março de 2026"
            :income      "R$ 1.000,00"
            :expense     "R$ 1.234,56"
            :balance     "-R$ 234,56"
            :accumulated "R$ 265,44"}
           (second months)))))

(deftest entries-of-the-same-amount-keep-their-order
  (let [descriptions ["first" "second" "third"]]
    (is (= descriptions
           (map :description
                (:expenses (report-of (sample/same-amounts
                                       descriptions))))))))
