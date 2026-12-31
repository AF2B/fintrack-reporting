module FinTrack.Reporting.ServiceTest (tests) where

import Control.Exception (throwIO)
import Data.Aeson (Value (..), encode, object, toJSON, (.=))
import Data.ByteString qualified as ByteString
import Data.ByteString.Lazy (LazyByteString)
import Data.ByteString.Lazy qualified as LazyBytes
import Data.Proxy (Proxy (..))
import Data.Text (Text)
import Data.Text qualified as Text
import Data.Text.Encoding (encodeUtf8)
import FinTrack.Category (Builtin (..), Category (..), builtins)
import FinTrack.Direction (Direction (..))
import FinTrack.Reporting.Api (Api, Dependencies (..), api)
import FinTrack.Reporting.Document (Document)
import FinTrack.Reporting.Sample (today)
import FinTrack.Reporting.Source qualified as Source
import FinTrack.Reporting.Typst (Compiler, Failure (..))
import FinTrack.Reporting.Typst qualified as Typst
import FinTrack.Service.Http (application)
import FinTrack.Service.Testing
import Network.HTTP.Types (status200, status404)
import Network.Wai (Application, pathInfo, responseLBS)
import Network.Wai.Handler.Warp (testWithApplication)
import Test.Tasty (TestTree, testGroup)
import Test.Tasty.HUnit (Assertion, assertBool, testCase, (@?=))

-- | The service with the real Typst, and other services that always answer the same.
tests :: Compiler -> IO TestTree
tests compiler =
  pure $
    testGroup
      "service"
      [ testCase "the report of a month" $
          asking (answering "in_progress") drawing $ \person -> do
            reply <- get person "/reports/months/2026-03"
            isReport "fintrack-2026-03.pdf" reply
      , testCase "the report of the history" $
          asking (answering "completed") drawing $ \person -> do
            reply <- get person "/reports/history"
            isReport "fintrack-historico.pdf" reply
      , testCase "a status that nobody knows is not guessed" $
          asking (answering "paused") drawing $ \person -> do
            refusal <- codeOf (get person "/reports/months/2026-03")
            refusal @?= (502, Just "service_unavailable")
      , testCase "a service that does not answer" $
          asking nobody drawing $ \person -> do
            refusal <- codeOf (get person "/reports/history")
            refusal @?= (502, Just "service_unavailable")
      , testCase "too many documents at once" $
          asking (answering "completed") (\_ _ -> throwIO Busy) $ \person -> do
            refusal <- codeOf (get person "/reports/history")
            refusal @?= (503, Just "unavailable")
      , testCase "a month that does not exist" $
          asking nobody drawing $
            \person -> expect 404 (get person "/reports/months/2026-13")
      ]
 where
  drawing = Typst.pdf compiler

isReport :: Text -> Reply -> Assertion
isReport name reply = do
  reply.status @?= 200
  assertBool "it is a PDF" ("%PDF-" `LazyBytes.isPrefixOf` reply.body)
  assertBool "it has a name" (encodeUtf8 name `ByteString.isInfixOf` foldMap snd reply.headers)

-- | Runs a scenario against the service, with one program in the place of the others.
asking
  :: Application
  -> (LazyByteString -> Document -> IO LazyByteString)
  -> (Person -> Assertion)
  -> Assertion
asking others typeset scenario =
  testWithApplication (pure others) $ \port -> do
    let address = "http://127.0.0.1:" <> Text.show port
    source <- Source.connect address address
    service <- quietService
    newPerson (application service (Proxy @Api) (api Dependencies{source, typeset, today = pure today}))
      >>= scenario

nobody :: Application
nobody _ respond = respond (responseLBS status404 [] "")

-- | Answers what the ledger and the goals would, with a goal in the status.
answering :: Text -> Application
answering status request respond = respond . maybe (responseLBS status404 [] "") ok $ case pathInfo request of
  ["transactions"] ->
    Just
      (object ["closed" .= True, "transactions" .= [entry], "summary" .= summary, "spending" .= [spent]])
  ["archives"] ->
    Just
      (object ["months" .= [archived], "summary" .= summary, "spending" .= [spent], "count" .= (1 :: Int)])
  ["archives", "transactions"] -> Just (toJSON [entry])
  ["categories"] -> Just (toJSON builtins)
  ["goals"] -> Just (object ["goals" .= [goal]])
  _ -> Nothing
 where
  ok = responseLBS status200 [] . encode
  cents = 12_345 :: Int
  entry =
    object
      [ "id" .= (1 :: Int)
      , "description" .= ("Mercado" :: Text)
      , "category" .= Builtin Food
      , "direction" .= Expense
      , "amount_cents" .= cents
      , "date" .= today
      ]
  summary =
    object
      [ "income_cents" .= cents
      , "expense_cents" .= cents
      , "balance_cents" .= (0 :: Int)
      , "spending_rate_bp" .= cents
      ]
  spent = object ["category" .= Builtin Food, "total_cents" .= cents, "share_bp" .= (10_000 :: Int)]
  archived = object ["month" .= ("2026-03" :: Text), "summary" .= summary, "accumulated_cents" .= cents]
  goal =
    object
      [ "name" .= ("Viagem" :: Text)
      , "kind" .= ("reserva" :: Text)
      , "target_cents" .= cents
      , "saved_cents" .= cents
      , "deadline" .= Null
      , "progress_bp" .= (10_000 :: Int)
      , "status" .= status
      ]
