(ns fintrack.reporting.typst-test
  "It needs Typst, which `make bin/typst` brings."
  (:require
   [borba.railway :as railway]
   [clojure.string :as str]
   [clojure.test :refer [are deftest is]]
   [fintrack.reporting.api :as api]
   [fintrack.reporting.document :as document]
   [fintrack.reporting.sample :as sample]
   [fintrack.reporting.typst :as typst]))

(set! *warn-on-reflection* true)

(def ^:private binary "bin/typst")
(def ^:private fonts "fonts")

(def ^:private compiler (delay (typst/start binary fonts)))

(defn- draw
  [template content]
  (typst/pdf @compiler template content))

(defn- pdf?
  [drawn]
  (and (railway/right? drawn)
       (str/starts-with? (String. ^bytes (railway/unwrap drawn) "ISO-8859-1")
                         "%PDF-")))

(defn- month-of
  [content]
  (document/of-month sample/today
                     sample/labels
                     sample/march
                     content
                     sample/goals))

(deftest every-report-is-drawn
  (are [report] (pdf? (draw api/template report))
    (month-of sample/busy-month)
    (month-of sample/empty-month)
    (document/of-history sample/today
                         sample/labels
                         sample/history
                         (:transactions sample/busy-month))
    (document/of-history sample/today sample/labels sample/empty-history [])))

(defn- holds?
  "Tells whether something is true where the template draws."
  [condition]
  (pdf? (draw (str api/template "#context assert(" condition ")")
              (month-of sample/busy-month))))

(deftest a-word-that-does-not-fit-breaks
  (is (holds? (str "measure(block(width: 60pt, \"x\" * 200)).height"
                   " > 10 * measure(\"x\").height"))))

(deftest no-font-has-emoji
  (are [written drawn]
       (holds? (str "measure(\"" written "\").width == measure(\"" drawn
                    "\").width"))
    "Bolo 🎂"                        "Bolo"
    "Bolo 🎂 de festa"               "Bolo de festa"
    "Família 👨‍👩‍👧 e ❤️ 👍🏽 🇧🇷" "Família e"
    "Nota 10 # * © ™ 1ª"             "Nota 10 # * © ™ 1ª"))

(deftest the-data-is-only-text-whatever-is-in-it
  (is (pdf? (draw "#assert.eq(data.text, \"\\\"#panic()\\\\ \\n$x$\")"
                  {:text "\"#panic()\\ \n$x$"}))))

(deftest a-template-with-an-error-is-refused
  (let [failure (railway/unwrap (draw "#panic()" {}))]
    (is (= :refused (:error failure)))
    (is (str/includes? (:message failure) "panicked"))))

(deftest what-is-missing-is-told-at-the-start
  (is (thrown-with-msg? Exception
                        #"the font Inter is missing"
                        (typst/start binary "fonts/none")))
  (is (thrown? Exception (typst/start "bin/none" fonts))))
