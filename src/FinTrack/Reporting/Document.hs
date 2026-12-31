-- | Decides what a report says, with every text ready for a person to read.
module FinTrack.Reporting.Document
  ( -- * Reports
    ofMonth
  , ofHistory

    -- * What is in a report
  , Document (..)
  , Figure (..)
  , Bar (..)
  , ExpenseLine (..)
  , MonthLine (..)
  , GoalLine (..)
  , Tone (..)
  , Section (..)
  )
where

import Data.Aeson (ToJSON (..), object, (.=))
import Data.List (sortOn)
import Data.Map.Strict qualified as Map
import Data.Ord (Down (..))
import Data.Text (Text)
import Data.Text qualified as Text
import FinTrack.Calendar (Date)
import FinTrack.Calendar qualified as Calendar
import FinTrack.Category (Category)
import FinTrack.Direction (Direction (..))
import FinTrack.Money (BasisPoints (..))
import FinTrack.Money qualified as Money
import FinTrack.Reporting.Content

-- | Everything that the template draws.
data Document = Document
  { title :: Text
  , subtitle :: Text
  , generatedOn :: Text
  , figures :: [Figure]
  , flow :: [Bar]
  -- ^ income against expense
  , categories :: [Bar]
  , expenses :: [ExpenseLine]
  , section :: Section
  }

-- | What only one of the reports has.
data Section
  = Goals [GoalLine]
  | Months [MonthLine]
  deriving stock (Eq, Show)

instance ToJSON Document where
  toJSON document =
    object
      [ "title" .= document.title
      , "subtitle" .= document.subtitle
      , "generated_on" .= document.generatedOn
      , "figures" .= document.figures
      , "flow" .= document.flow
      , "categories" .= document.categories
      , "expenses" .= document.expenses
      , "months" .= months
      , "goals" .= goals
      ]
   where
    (months, goals) = case document.section of
      Months lines' -> (Just lines', Nothing)
      Goals lines' -> (Nothing, Just lines')

-- | A number that opens the report.
data Figure = Figure
  { label :: Text
  , value :: Text
  }
  deriving stock (Eq, Show)

instance ToJSON Figure where
  toJSON figure = object ["label" .= figure.label, "value" .= figure.value]

-- | A line of a chart of bars.
data Bar = Bar
  { label :: Text
  , value :: Text
  , share :: Maybe Text
  -- ^ nothing when a share means nothing
  , length :: BasisPoints
  -- ^ the part of the longest bar
  }
  deriving stock (Eq, Show)

instance ToJSON Bar where
  toJSON bar =
    object
      [ "label" .= bar.label
      , "value" .= bar.value
      , "share" .= bar.share
      , "length" .= bar.length
      ]

-- | One of the largest expenses.
data ExpenseLine = ExpenseLine
  { date :: Text
  , description :: Text
  , category :: Text
  , amount :: Text
  }
  deriving stock (Eq, Show)

instance ToJSON ExpenseLine where
  toJSON line =
    object
      [ "date" .= line.date
      , "description" .= line.description
      , "category" .= line.category
      , "amount" .= line.amount
      ]

-- | A month beside the others.
data MonthLine = MonthLine
  { month :: Text
  , income :: Text
  , expense :: Text
  , balance :: Text
  , accumulated :: Text
  }
  deriving stock (Eq, Show)

instance ToJSON MonthLine where
  toJSON line =
    object
      [ "month" .= line.month
      , "income" .= line.income
      , "expense" .= line.expense
      , "balance" .= line.balance
      , "accumulated" .= line.accumulated
      ]

-- | A goal and how it is going.
data GoalLine = GoalLine
  { name :: Text
  , kind :: Text
  , deadline :: Text
  , saved :: Text
  , target :: Text
  , progress :: Text
  , status :: Text
  , tone :: Tone
  }
  deriving stock (Eq, Show)

instance ToJSON GoalLine where
  toJSON line =
    object
      [ "name" .= line.name
      , "kind" .= line.kind
      , "deadline" .= line.deadline
      , "saved" .= line.saved
      , "target" .= line.target
      , "progress" .= line.progress
      , "status" .= line.status
      , "tone" .= line.tone
      ]

-- | The color of a text, as the template knows it.
data Tone = Neutral | Good | Bad
  deriving stock (Eq, Show)

instance ToJSON Tone where
  toJSON tone = toJSON @Text $ case tone of
    Neutral -> "neutral"
    Good -> "good"
    Bad -> "bad"

-- | The report of a month.
ofMonth
  :: Date
  -- ^ the day that the report carries
  -> Labels
  -> Calendar.Month
  -> Month
  -- ^ what the ledger has about the month
  -> [Goal]
  -- ^ every goal, as it is today
  -> Document
ofMonth today labels name month goals =
  Document
    { title = "Relatório de " <> monthName name
    , subtitle = state <> " · " <> countLabel (Prelude.length month.entries)
    , generatedOn = dayLabel today
    , figures = figuresOf month.summary
    , flow = flowOf month.summary
    , categories = largestCategories labels month.spending
    , expenses = largestExpenses labels month.entries
    , section = Goals (map goalLine goals)
    }
 where
  state = if month.isClosed then "Mês fechado" else "Mês aberto"

-- | The report of everything that was archived.
ofHistory
  :: Date
  -- ^ the day that the report carries
  -> Labels
  -> History
  -> [Entry]
  -- ^ every archived entry
  -> Document
ofHistory today labels history entries =
  Document
    { title = "Relatório do histórico"
    , subtitle = "Meses fechados e arquivos importados · " <> countLabel history.count
    , generatedOn = dayLabel today
    , figures = figuresOf history.summary
    , flow = flowOf history.summary
    , categories = largestCategories labels history.spending
    , expenses = largestExpenses labels entries
    , section = Months (map monthLine history.months)
    }

figuresOf :: Summary -> [Figure]
figuresOf summary =
  [ Figure incomeLabel (Money.render summary.income)
  , Figure expenseLabel (Money.render summary.expense)
  , Figure "Saldo" (Money.render summary.balance)
  , Figure "Renda gasta" rate
  ]
 where
  -- Without an income there is nothing to compare with.
  rate = if summary.income == Money.zero then noValue else shareLabel summary.spendingRate

flowOf :: Summary -> [Bar]
flowOf summary
  | longest == Money.zero = []
  | otherwise = [bar incomeLabel summary.income, bar expenseLabel summary.expense]
 where
  longest = max summary.income summary.expense
  bar label amount =
    Bar{label, value = Money.render amount, share = Nothing, length = Money.share amount longest}

largestCategories :: Labels -> [Spent] -> [Bar]
largestCategories labels spending =
  [ Bar
      { label = labelOf labels spent.category
      , value = Money.render spent.total
      , share = Just (shareLabel spent.share)
      , length = Money.share spent.total longest
      }
  | spent <- largest
  ]
 where
  largest = take shownCategories (sortOn (Down . (.total)) spending)
  longest = foldr (max . (.total)) Money.zero largest
  shownCategories = 5

-- | Entries of the same amount stay in the order of the ledger.
largestExpenses :: Labels -> [Entry] -> [ExpenseLine]
largestExpenses labels entries =
  [ ExpenseLine
      { date = dayLabel entry.date
      , description = entry.description
      , category = labelOf labels entry.category
      , amount = Money.render entry.amount
      }
  | entry <- take shownExpenses (sortOn (Down . (.amount)) expenses)
  ]
 where
  expenses = filter ((== Expense) . (.direction)) entries
  shownExpenses = 10

monthLine :: ArchivedMonth -> MonthLine
monthLine archived =
  MonthLine
    { month = monthName archived.month
    , income = Money.render archived.summary.income
    , expense = Money.render archived.summary.expense
    , balance = Money.render archived.summary.balance
    , accumulated = Money.render archived.accumulated
    }

goalLine :: Goal -> GoalLine
goalLine goal =
  GoalLine
    { name = goal.name
    , kind = kindLabel goal.kind
    , deadline = maybe noValue shortMonth goal.deadline
    , saved = Money.render goal.saved
    , target = Money.render goal.target
    , progress = shareLabel goal.progress
    , status
    , tone
    }
 where
  (status, tone) = statusLabel goal.status
  shortMonth month = twoDigits (Calendar.monthOfYear month) <> "/" <> Text.show (Calendar.yearOf month)

kindLabel :: Kind -> Text
kindLabel = \case
  Reserve -> "Reserva"
  Purchase -> "Compra"
  Debt -> "Quitar dívida"
  Investment -> "Investimento"

-- | Only a goal that is late is an error.
statusLabel :: Status -> (Text, Tone)
statusLabel = \case
  Completed -> ("Concluída", Good)
  Overdue -> ("Atrasada", Bad)
  AtRisk -> ("Em risco", Neutral)
  NeedsAttention -> ("Atenção", Neutral)
  InProgress -> ("Em andamento", Neutral)

incomeLabel, expenseLabel, noValue :: Text
incomeLabel = "Entradas"
expenseLabel = "Saídas"
noValue = "—"

labelOf :: Labels -> Category -> Text
labelOf labels category = Map.findWithDefault "Categoria removida" category labels

countLabel :: Int -> Text
countLabel = \case
  1 -> "1 lançamento"
  count -> Text.show count <> " lançamentos"

-- | A proportion with one decimal, such as @12,3%@.
shareLabel :: BasisPoints -> Text
shareLabel (BasisPoints points) = Text.show percent <> "," <> Text.show tenth <> "%"
 where
  (percent, tenth) = tenths `divMod` 10
  tenths = (points + pointsInTenth `div` 2) `div` pointsInTenth
  pointsInTenth = 10

-- | A day such as @15/04/2026@.
dayLabel :: Date -> Text
dayLabel date =
  Text.intercalate
    "/"
    [ twoDigits (Calendar.dayOfMonth date)
    , twoDigits (Calendar.monthOfYear month)
    , Text.show (Calendar.yearOf month)
    ]
 where
  month = Calendar.monthOf date

twoDigits :: Int -> Text
twoDigits = Text.justifyRight 2 '0' . Text.show

monthName :: Calendar.Month -> Text
monthName month = name <> " de " <> Text.show (Calendar.yearOf month)
 where
  name = mconcat (take 1 (drop (Calendar.monthOfYear month - 1) names))
  names =
    [ "janeiro"
    , "fevereiro"
    , "março"
    , "abril"
    , "maio"
    , "junho"
    , "julho"
    , "agosto"
    , "setembro"
    , "outubro"
    , "novembro"
    , "dezembro"
    ]
