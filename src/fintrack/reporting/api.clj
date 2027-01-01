(ns fintrack.reporting.api
  "What answers each route."
  (:require
   [borba.handlers.registry :as registry]
   [borba.railway :as railway]
   [clojure.java.io :as io]
   [fintrack.reporting.document :as document]
   [fintrack.reporting.source :as source]
   [fintrack.result :as result]
   [fintrack.service.fields :as fields]
   [fintrack.service.file :as file]
   [fintrack.service.http :as http]
   [fintrack.service.log :as log]
   [fintrack.service.problem :as problem])
  (:import
   (java.time Clock LocalDate)))

(set! *warn-on-reflection* true)

(def template
  "The source that draws a report."
  (slurp (io/resource "fintrack/reporting/report.typ")))

(defn- refused
  "Returns the refusal of a document that was not drawn."
  [{:keys [error message]} request-id]
  (case error
    :busy
    (problem/refuse problem/unavailable)

    (:refused :too-slow)
    (do (log/error "the report was not drawn"
                   {:error (str (name error) ": " message)
                    :request-id request-id})
        (problem/refuse problem/internal-error))))

(defn- draw
  "Returns the answer that is a report."
  [{:keys [pdf]}
   {:keys [request-id]}
   file-name
   report]
  (let [drawn   (pdf template report)
        content (railway/unwrap drawn)]
    (if (railway/left? drawn)
      (refused content request-id)
      (file/response {:file-name  file-name
                      :media-type file/pdf
                      :purpose    :download
                      :content    content}))))

(defn- today
  "Returns the day where the owners live."
  [^Clock clock]
  (LocalDate/now clock))

(defmethod registry/handler :reporting.report/month
  [_ {:keys [clock compiler source]}]
  (http/owned
   (fn [request]
     (result/attempt
      [month                  (http/path request :month fields/month)
       [content labels goals] (result/at-once
                               #(source/month source request month)
                               #(source/labels source request)
                               #(source/goals source request))]
       (draw compiler
             request
             (str "fintrack-" month ".pdf")
             (document/of-month (today clock) labels month content goals))))))

(defmethod registry/handler :reporting.report/history
  [_ {:keys [clock compiler source]}]
  (http/owned
   (fn [request]
     (result/attempt
      [[history entries labels] (result/at-once
                                 #(source/history source request)
                                 #(source/archived source request)
                                 #(source/labels source request))]
       (draw compiler
             request
             "fintrack-historico.pdf"
             (document/of-history (today clock) labels history entries))))))
