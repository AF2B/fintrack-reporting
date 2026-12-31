-- | What the other services tell about a person, in the part that a report uses.
module FinTrack.Reporting.Content
  ( -- * Entries
    Month (..)
  , Summary (..)
  , Spent (..)
  , Entry (..)

    -- * History
  , History (..)
  , ArchivedMonth (..)

    -- * Categories
  , Labels
  , labelsOf

    -- * Goals
  , Goal (..)
  , Kind (..)
  , Status (..)
  )
where

import Data.Aeson (FromJSON (..), Value, withObject, withText, (.:), (.:?))
import Data.Aeson.Types (Parser)
import Data.Foldable (find)
import Data.Map.Strict (Map)
import Data.Map.Strict qualified as Map
import Data.Text (Text)
import Data.Text qualified as Text
import FinTrack.Calendar (Date)
import FinTrack.Calendar qualified as Calendar
import FinTrack.Category (Category, Info (..))
import FinTrack.Direction (Direction)
import FinTrack.Money (BasisPoints, Cents)

-- | A month of the ledger.
data Month = Month
  { isClosed :: Bool
  , entries :: [Entry]
  , summary :: Summary
  , spending :: [Spent]
  }

instance FromJSON Month where
  parseJSON = withObject "Month" $ \fields ->
    Month
      <$> fields .: "closed"
      <*> fields .: "transactions"
      <*> fields .: "summary"
      <*> fields .: "spending"

-- | The totals of a period, as the ledger calculated them.
data Summary = Summary
  { income :: Cents
  , expense :: Cents
  , balance :: Cents
  , spendingRate :: BasisPoints
  }

instance FromJSON Summary where
  parseJSON = withObject "Summary" $ \fields ->
    Summary
      <$> fields .: "income_cents"
      <*> fields .: "expense_cents"
      <*> fields .: "balance_cents"
      <*> fields .: "spending_rate_bp"

-- | How much went to a category.
data Spent = Spent
  { category :: Category
  , total :: Cents
  , share :: BasisPoints
  }

instance FromJSON Spent where
  parseJSON = withObject "Spent" $ \fields ->
    Spent <$> fields .: "category" <*> fields .: "total_cents" <*> fields .: "share_bp"

-- | Money that came in or went out.
data Entry = Entry
  { description :: Text
  , category :: Category
  , direction :: Direction
  , amount :: Cents
  , date :: Date
  }

instance FromJSON Entry where
  parseJSON = withObject "Entry" $ \fields ->
    Entry
      <$> fields .: "description"
      <*> fields .: "category"
      <*> fields .: "direction"
      <*> fields .: "amount_cents"
      <*> fields .: "date"

-- | Everything that a person archived, as the ledger compares it.
data History = History
  { months :: [ArchivedMonth]
  -- ^ the oldest first
  , summary :: Summary
  , spending :: [Spent]
  , count :: Int
  -- ^ how many entries there are
  }

instance FromJSON History where
  parseJSON = withObject "History" $ \fields ->
    History
      <$> fields .: "months"
      <*> fields .: "summary"
      <*> fields .: "spending"
      <*> fields .: "count"

-- | A month of the history.
data ArchivedMonth = ArchivedMonth
  { month :: Calendar.Month
  , summary :: Summary
  , accumulated :: Cents
  }

instance FromJSON ArchivedMonth where
  parseJSON = withObject "ArchivedMonth" $ \fields ->
    ArchivedMonth <$> fields .: "month" <*> fields .: "summary" <*> fields .: "accumulated_cents"

-- | The name of each category.
type Labels = Map Category Text

-- | The names of some categories.
labelsOf :: [Info] -> Labels
labelsOf categories = Map.fromList [(info.category, info.label) | info <- categories]

-- | A goal as it is today.
data Goal = Goal
  { name :: Text
  , kind :: Kind
  , target :: Cents
  , saved :: Cents
  , deadline :: Maybe Calendar.Month
  , progress :: BasisPoints
  , status :: Status
  }

instance FromJSON Goal where
  parseJSON = withObject "Goal" $ \fields ->
    Goal
      <$> fields .: "name"
      <*> fields .: "kind"
      <*> fields .: "target_cents"
      <*> fields .: "saved_cents"
      <*> fields .:? "deadline"
      <*> fields .: "progress_bp"
      <*> fields .: "status"

-- | What a goal is for.
data Kind = Reserve | Purchase | Debt | Investment
  deriving stock (Bounded, Enum, Eq, Show)

instance FromJSON Kind where
  parseJSON = oneOf "kind of goal" $ \case
    Reserve -> "reserva"
    Purchase -> "compra"
    Debt -> "divida"
    Investment -> "investimento"

-- | How a goal is going.
data Status = Completed | Overdue | AtRisk | NeedsAttention | InProgress
  deriving stock (Bounded, Enum, Eq, Show)

instance FromJSON Status where
  parseJSON = oneOf "status of a goal" $ \case
    Completed -> "completed"
    Overdue -> "overdue"
    AtRisk -> "at_risk"
    NeedsAttention -> "attention"
    InProgress -> "in_progress"

-- | Reads a value of a closed set by its code. A code that nobody knows is refused: a
-- report never shows a guess.
oneOf :: (Bounded a, Enum a) => String -> (a -> Text) -> Value -> Parser a
oneOf what codeOf = withText what $ \written ->
  maybe
    (fail ("unknown " <> what <> ": " <> Text.unpack written))
    pure
    (find ((== written) . codeOf) [minBound ..])
