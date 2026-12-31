-- | A person with more of everything than a report shows. Nobody here is real.
module FinTrack.Reporting.Sample
  ( today
  , march
  , labels
  , busyMonth
  , emptyMonth
  , goals
  , history
  , day
  , month
  )
where

import Data.Maybe (fromMaybe)
import Data.Text (Text)
import Data.Text qualified as Text
import FinTrack.Calendar (Date)
import FinTrack.Calendar qualified as Calendar
import FinTrack.Category (Builtin (..), Category (..), Info (..), builtins)
import FinTrack.Direction (Direction (..))
import FinTrack.Money (BasisPoints (..), Cents)
import FinTrack.Money qualified as Money
import FinTrack.Reporting.Content

today :: Date
today = day "2026-04-15"

march :: Calendar.Month
march = month "2026-03"

-- | The second of the categories has no name: somebody removed it.
labels :: Labels
labels = labelsOf (take 1 builtins <> drop 2 builtins)

emptyMonth :: Month
emptyMonth =
  Month
    { isClosed = False
    , entries = []
    , summary = Summary Money.zero Money.zero Money.zero (BasisPoints 0)
    , spending = []
    }

busyMonth :: Month
busyMonth =
  Month
    { isClosed = True
    , entries = salary : map purchase [1 .. 12]
    , summary =
        Summary (Money.cents 100_000) (Money.cents 123_456) (Money.cents (-23_456)) (BasisPoints 12_346)
    , spending = zipWith spent (take 6 builtins) [1 ..]
    }
 where
  salary = entry "Salário" Income (Money.cents 100_000)
  purchase number =
    entry ("Compra #" <> Text.show number <> " com $texto$ *solto*") Expense (Money.cents number)
  entry description direction amount =
    Entry{description, category = Builtin Other, direction, amount, date = day "2026-03-10"}
  spent info place =
    Spent{category = info.category, total = Money.cents (50_000 `div` place), share = BasisPoints 1_000}

-- | One goal in each status.
goals :: [Goal]
goals = zipWith goal [minBound ..] (cycle [minBound ..])
 where
  goal status kind =
    Goal
      { name = "Meta"
      , kind
      , target = Money.cents 1_000_000
      , saved = Money.cents 250_000
      , deadline = if status == Completed then Nothing else Just (month "2026-12")
      , progress = BasisPoints 2_500
      , status
      }

history :: History
history =
  History
    { months =
        [ ArchivedMonth (month "2026-02") (Summary income Money.zero income (BasisPoints 0)) income
        , ArchivedMonth march busyMonth.summary (Money.cents 26_544)
        ]
    , summary = busyMonth.summary
    , spending = busyMonth.spending
    , count = 14
    }
 where
  income = Money.cents 50_000 :: Cents

day :: Text -> Date
day text = fromMaybe (error "a day of the tests") (Calendar.parseDate text)

month :: Text -> Calendar.Month
month text = fromMaybe (error "a month of the tests") (Calendar.parseMonth text)
