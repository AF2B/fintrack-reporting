module FinTrack.Reporting.DocumentTest (tests) where

import Data.Maybe (listToMaybe)
import FinTrack.Category (Builtin (..), Category (..))
import FinTrack.Direction (Direction (..))
import FinTrack.Money qualified as Money
import FinTrack.Reporting.Content (Entry (..), Month (..))
import FinTrack.Reporting.Document
import FinTrack.Reporting.Sample
import Test.Tasty (TestTree, testGroup)
import Test.Tasty.HUnit (Assertion, testCase, (@?=))

tests :: TestTree
tests =
  testGroup
    "what a report says"
    [ testCase "the numbers of a month" monthNumbers
    , testCase "only the largest categories and expenses" onlyTheLargest
    , testCase "a month without entries" nothingRecorded
    , testCase "goals, with the color of their status" goalLines
    , testCase "the history, month by month" historyLines
    , testCase "entries of the same amount keep their order" sameAmounts
    ]

reportOf :: Month -> Document
reportOf content = ofMonth today labels march content goals

monthNumbers :: Assertion
monthNumbers = do
  document.title @?= "Relatório de março de 2026"
  document.subtitle @?= "Mês fechado · 13 lançamentos"
  document.generatedOn @?= "15/04/2026"
  document.figures
    @?= [ Figure "Entradas" "R$ 1.000,00"
        , Figure "Saídas" "R$ 1.234,56"
        , Figure "Saldo" "-R$ 234,56"
        , Figure "Renda gasta" "123,5%"
        ]
  map (.length) document.flow @?= [Money.BasisPoints 8_100, Money.whole]
 where
  document = reportOf busyMonth

onlyTheLargest :: Assertion
onlyTheLargest = do
  Prelude.length document.categories @?= 5
  map (.label) (take 2 document.categories) @?= ["Moradia", "Categoria removida"]
  Prelude.length document.expenses @?= 10
  map (.amount) (take 1 document.expenses) @?= ["R$ 0,12"]
  map (.amount) (drop 9 document.expenses) @?= ["R$ 0,03"]
 where
  document = reportOf busyMonth

nothingRecorded :: Assertion
nothingRecorded = do
  document.subtitle @?= "Mês aberto · 0 lançamentos"
  document.flow @?= []
  drop 3 document.figures @?= [Figure "Renda gasta" "—"]
 where
  document = reportOf emptyMonth

goalLines :: Assertion
goalLines = case document.section of
  Months _ -> fail "a month has goals"
  Goals lines' -> do
    map (.tone) lines' @?= [Good, Bad, Neutral, Neutral, Neutral]
    fmap (.deadline) (listToMaybe lines') @?= Just "—"
    take 1 (drop 1 lines')
      @?= [ GoalLine
              { name = "Meta"
              , kind = "Compra"
              , deadline = "12/2026"
              , saved = "R$ 2.500,00"
              , target = "R$ 10.000,00"
              , progress = "25,0%"
              , status = "Atrasada"
              , tone = Bad
              }
          ]
 where
  document = reportOf emptyMonth

historyLines :: Assertion
historyLines = do
  document.subtitle @?= "Meses fechados e arquivos importados · 14 lançamentos"
  case document.section of
    Goals _ -> fail "the history says nothing about goals"
    Months lines' ->
      drop 1 lines'
        @?= [ MonthLine
                { month = "março de 2026"
                , income = "R$ 1.000,00"
                , expense = "R$ 1.234,56"
                , balance = "-R$ 234,56"
                , accumulated = "R$ 265,44"
                }
            ]
 where
  document = ofHistory today labels history busyMonth.entries

sameAmounts :: Assertion
sameAmounts = map (.description) document.expenses @?= ["first", "second", "third"]
 where
  document = reportOf busyMonth{entries = map named ["first", "second", "third"]}
  named description =
    Entry{description, category = Builtin Other, direction = Expense, amount = Money.zero, date = today}
