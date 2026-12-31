-- | Turns what a person recorded into a PDF. It keeps nothing.
module FinTrack.Reporting
  ( program
  )
where

import Data.Proxy (Proxy (..))
import Data.Text (Text)
import FinTrack.Reporting.Api (Api, Dependencies (..), api)
import FinTrack.Reporting.Source qualified as Source
import FinTrack.Reporting.Typst qualified as Typst
import FinTrack.Service (Common (..), commonSettings, start, today)
import FinTrack.Service.Http (application)
import FinTrack.Service.Program (Program (..), serve)
import FinTrack.Service.Settings (Settings)
import FinTrack.Service.Settings qualified as Settings

-- | The service as a program.
program
  :: Text
  -- ^ the version
  -> Program
program version =
  Program
    { name = "reporting"
    , summary = "Reports in PDF"
    , commands = [serve (answerRequests version)]
    }

data ReportingSettings = ReportingSettings
  { common :: Common
  , ledger :: Text
  , goals :: Text
  , typst :: Text
  , fonts :: Text
  }

settings :: Settings ReportingSettings
settings =
  ReportingSettings
    <$> commonSettings ":8083" "127.0.0.1:9093"
    <*> Settings.withDefault "LEDGER_URL" "http://127.0.0.1:8081" Settings.url
    <*> Settings.withDefault "GOALS_URL" "http://127.0.0.1:8082" Settings.url
    <*> Settings.withDefault "TYPST_BINARY" "bin/typst" Settings.text
    <*> Settings.withDefault "FONTS_DIR" "fonts" Settings.text

answerRequests :: Text -> IO ()
answerRequests version = do
  chosen <- Settings.load settings
  source <- Source.connect chosen.ledger chosen.goals
  compiler <- Typst.start chosen.typst chosen.fonts
  start version timeLimit chosen.common $ \service ->
    pure
      ( application
          service
          (Proxy @Api)
          (api Dependencies{source, typeset = Typst.pdf compiler, today = today chosen.common.zone})
      )
 where
  -- The gateway gives up after 45 seconds.
  timeLimit = 40
