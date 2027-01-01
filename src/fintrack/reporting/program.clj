(ns fintrack.reporting.program
  "The program of the service: what it is called, and where its configuration
   is. It turns what a person recorded into a PDF, and keeps nothing."
  (:gen-class)
  (:require
   [fintrack.service.program :as program]))

(def service
  "The service, as a program with several of them takes it."
  {:name    "reporting"
   :summary "Reports in PDF"
   :config  "fintrack/reporting/config.edn"})

(defn -main
  "Runs the service alone.
   - arguments: the words of the command line"
  [& arguments]
  (program/start {:version "development" :services [service]} arguments))
