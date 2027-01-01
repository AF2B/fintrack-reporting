(ns fintrack.reporting.typst
  "Turns a template and its data into a PDF, with the program Typst, one
   document per core at the same time. Nothing touches the disk.

   What goes wrong is a failure:
   - :busy, when nobody finished in time to let the document start
   - :too-slow, when Typst took too long
   - :refused, with the start of what Typst said as the :message"
  (:require
   [borba.railway :as railway]
   [clojure.string :as str]
   [fintrack.service.json :as json]
   [integrant.core :as ig])
  (:import
   (java.io IOException InputStream)
   (java.util.concurrent Semaphore TimeUnit)))

(set! *warn-on-reflection* true)

(def ^:private families
  "The fonts of the design system."
  ["Inter" "JetBrains Mono" "Playfair Display"])

(def ^:private wait-limit-ms 10000)
(def ^:private compile-limit-ms 20000)

(def ^:private max-message-bytes
  "The rest of what Typst says could repeat the data of a person."
  300)

(defn- write!
  "Gives the input to a program. One that ends before reading all of it already
   told why."
  [^Process process ^bytes input]
  (try
    (with-open [stream (.getOutputStream process)]
      (.write stream input))
    (catch IOException _
      nil)))

(defn- all-of
  [^InputStream stream]
  (with-open [content stream]
    (.readAllBytes content)))

(defn- command
  "Returns a program that is ready to start. It sees no variable of this
   service."
  ^ProcessBuilder [{:keys [binary fonts]} arguments]
  (let [words   (concat [binary]
                        arguments
                        ["--font-path" fonts
                         "--ignore-system-fonts"
                         "--ignore-embedded-fonts"])
        builder (ProcessBuilder. ^java.util.List (vec words))]
    (.clear (.environment builder))
    builder))

(defn- run
  "Runs a command of Typst, and returns what it writes, or the failure."
  [compiler
   arguments
   input]
  (let [process (.start (command compiler arguments))
        output  (future (all-of (.getInputStream process)))
        errors  (future (all-of (.getErrorStream process)))]
    (future (write! process input))
    (cond
      (not (.waitFor process compile-limit-ms TimeUnit/MILLISECONDS))
      (do (.destroyForcibly process)
          (railway/failure :too-slow))

      (zero? (.exitValue process))
      (railway/right @output)

      :else
      (let [^bytes said @errors]
        (railway/failure :refused
                         {:message (String. said
                                            0
                                            (int (min (count said)
                                                      max-message-bytes))
                                            "UTF-8")})))))

(defn- quoted
  "Writes a text of Typst. JSON has no raw line break, so only these two letters
   have a meaning."
  [^bytes written]
  (str "\""
       (-> (String. written "UTF-8")
           (str/replace "\\" "\\\\")
           (str/replace "\"" "\\\""))
       "\""))

(defn- source
  "Returns a template with its data, which it reads from the name data."
  ^bytes [template content]
  (.getBytes (str "#let data = json(bytes("
                  (quoted (json/write content))
                  "))\n"
                  template)
             "UTF-8"))

(defn pdf
  "Draws a document, and returns the bytes of the PDF, or the failure.
   - compiler: what `start` returned
   - template: the source that draws it, which reads the content from the name
     data
   - content: the data"
  [compiler
   template
   content]
  (let [{:keys [^Semaphore places]} compiler]
    (if (.tryAcquire places wait-limit-ms TimeUnit/MILLISECONDS)
      (try
        (run compiler
             ["compile" "--format" "pdf" "-" "-"]
             (source template content))
        (finally
          (.release places)))
      (railway/failure :busy))))

(defn start
  "Checks that Typst runs and that it finds the fonts of the design system,
   which it would replace in silence, and returns what draws the documents. It
   throws when something is missing.
   - binary: where the program is
   - fonts: the directory of the fonts"
  [binary fonts]
  (let [compiler {:binary binary
                  :fonts  fonts
                  :places (Semaphore. (.availableProcessors
                                       (Runtime/getRuntime)))}
        listed   (run compiler ["fonts"] (byte-array 0))
        found    (railway/unwrap listed)]
    (when (railway/left? listed)
      (throw (ex-info "Typst does not run" found)))
    (let [known   (into #{} (map str/trim) (str/split-lines
                                            (String. ^bytes found "UTF-8")))
          missing (remove known families)]
      (when (seq missing)
        (throw (ex-info (str "the font " (first missing) " is missing")
                        {:fonts fonts})))
      compiler)))

(defmethod ig/init-key :fintrack.reporting/compiler
  [_ {:keys [binary fonts]}]
  (let [compiler (start binary fonts)]
    {:pdf #(pdf compiler %1 %2)}))
