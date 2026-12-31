{-# LANGUAGE TemplateHaskell #-}

-- | The routes of the service and what answers each one.
module FinTrack.Reporting.Api
  ( Api
  , Dependencies (..)
  , api
  , template
  )
where

import Control.Exception (throwIO, try)
import Control.Monad.IO.Class (liftIO)
import Data.ByteString.Lazy (LazyByteString)
import Data.ByteString.Lazy qualified as LazyBytes
import Data.FileEmbed (embedFile)
import Data.Text (Text)
import FinTrack.Calendar (Date, Month)
import FinTrack.Calendar qualified as Calendar
import FinTrack.Reporting.Document (Document)
import FinTrack.Reporting.Document qualified as Document
import FinTrack.Reporting.Source (Source (..))
import FinTrack.Reporting.Typst qualified as Typst
import FinTrack.Service.Http (Health, health)
import FinTrack.Service.Http.Action (Action)
import FinTrack.Service.Http.Action qualified as Action
import FinTrack.Service.Http.Combinators (Owned, Owner)
import FinTrack.Service.Http.File (File (..), Purpose (..), SendFile)
import FinTrack.Service.Problem qualified as Problem
import Servant.API
import Servant.Server (ServerT)

-- | Everything that the service answers.
type Api =
  Health
    :<|> Owned
      :> "reports"
      :> ( "months" :> Capture "month" Month :> SendFile
             :<|> "history" :> SendFile
         )

-- | What the routes need.
data Dependencies = Dependencies
  { source :: Source
  , typeset :: LazyByteString -> Document -> IO LazyByteString
  -- ^ draws a document with a template
  , today :: IO Date
  -- ^ the day where the owners live
  }

-- | Answers every route.
api :: Dependencies -> ServerT Api Action
api dependencies =
  health Nothing :<|> \owner -> monthReport dependencies owner :<|> historyReport dependencies owner

monthReport :: Dependencies -> Owner -> Month -> Action File
monthReport dependencies owner month = do
  ((entries, labels), goals) <-
    source.month owner month
      `Action.concurrently` source.labels owner
      `Action.concurrently` source.goals owner
  today <- liftIO dependencies.today
  draw
    dependencies
    ("fintrack-" <> Calendar.renderMonth month <> ".pdf")
    (Document.ofMonth today labels month entries goals)
 where
  source = dependencies.source

historyReport :: Dependencies -> Owner -> Action File
historyReport dependencies owner = do
  ((history, entries), labels) <-
    source.history owner
      `Action.concurrently` source.archived owner
      `Action.concurrently` source.labels owner
  today <- liftIO dependencies.today
  draw dependencies "fintrack-historico.pdf" (Document.ofHistory today labels history entries)
 where
  source = dependencies.source

draw :: Dependencies -> Text -> Document -> Action File
draw dependencies name document = do
  result <- liftIO (try (dependencies.typeset template document))
  case result of
    Right content -> pure File{name, mediaType = "application/pdf", purpose = Download, content}
    Left Typst.Busy -> Action.refuse Problem.unavailable
    Left failure -> liftIO (throwIO failure)

-- | The source that draws a report.
template :: LazyByteString
template = LazyBytes.fromStrict $(embedFile "template/report.typ")
