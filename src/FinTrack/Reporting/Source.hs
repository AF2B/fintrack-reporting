-- | Asks the other services what a person has.
module FinTrack.Reporting.Source
  ( Source (..)
  , connect
  )
where

import Data.Aeson (FromJSON (..), withObject, (.:))
import Data.Text (Text)
import FinTrack.Calendar qualified as Calendar
import FinTrack.Reporting.Content
import FinTrack.Service.Client qualified as Client
import FinTrack.Service.Http.Action (Action)
import FinTrack.Service.Http.Combinators (Owner)
import FinTrack.Service.Problem (Problem (..))

-- | What the reports need from the other services.
data Source = Source
  { month :: Owner -> Calendar.Month -> Action Month
  , history :: Owner -> Action History
  , archived :: Owner -> Action [Entry]
  -- ^ every entry of the history
  , labels :: Owner -> Action Labels
  -- ^ the names of the removed categories too
  , goals :: Owner -> Action [Goal]
  }

-- | Reaches the services at their addresses.
connect
  :: Text
  -- ^ the ledger, such as @http://ledger:8081@
  -> Text
  -- ^ the goals
  -> IO Source
connect ledgerUrl goalsUrl = do
  ledger <- Client.new timeLimit ledgerUrl unavailable
  goals <- Client.new timeLimit goalsUrl unavailable
  pure
    Source
      { month = \owner month ->
          Client.get ledger owner "/transactions" [("month", Calendar.renderMonth month)]
      , history = \owner -> Client.get ledger owner "/archives" []
      , archived = \owner -> Client.get ledger owner "/archives/transactions" []
      , labels = \owner -> labelsOf <$> Client.get ledger owner "/categories" []
      , goals = \owner -> (\(GoalList list) -> list) <$> Client.get goals owner "/goals" []
      }
 where
  timeLimit = 10
  unavailable = Problem{status = 502, code = "service_unavailable", title = "A service does not answer"}

newtype GoalList = GoalList [Goal]

instance FromJSON GoalList where
  parseJSON = withObject "Goals" $ \fields -> GoalList <$> fields .: "goals"
