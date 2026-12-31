module FinTrack.Reporting.TypstTest (tests) where

import Control.Exception (try)
import Control.Monad (void)
import Data.Aeson (object, (.=))
import Data.ByteString.Lazy (LazyByteString)
import Data.ByteString.Lazy qualified as LazyBytes
import Data.Text (Text)
import Data.Text qualified as Text
import Data.Text.Encoding (encodeUtf8)
import FinTrack.Reporting.Api (template)
import FinTrack.Reporting.Content (History (..), Month (..))
import FinTrack.Reporting.Document (Document)
import FinTrack.Reporting.Document qualified as Document
import FinTrack.Reporting.Sample
import FinTrack.Reporting.Typst (Compiler, Failure (..))
import FinTrack.Reporting.Typst qualified as Typst
import Test.Tasty (TestTree, testGroup)
import Test.Tasty.HUnit (Assertion, assertBool, assertFailure, testCase, (@?=))

tests :: Text -> Text -> Compiler -> TestTree
tests binary fonts compiler =
  testGroup
    "drawing"
    [ testCase "a busy month" (draws (monthOf busyMonth))
    , testCase "a month without anything" (draws (monthOf emptyMonth))
    , testCase "the history" (draws (Document.ofHistory today labels history busyMonth.entries))
    , testCase "a history without anything" $
        draws (Document.ofHistory today labels emptyHistory [])
    , testCase "a word that does not fit breaks" $
        holds "measure(block(width: 60pt, \"x\" * 200)).height > 10 * measure(\"x\").height"
    , testGroup
        "no font has emoji"
        [testCase (Text.unpack written) (sameWidth written drawn) | (written, drawn) <- emoji]
    , testCase "the data is only text, whatever is in it" $ do
        let text = "\"#panic()\\ \n$x$" :: Text
        _ <-
          Typst.pdf compiler "#assert.eq(data.text, \"\\\"#panic()\\\\ \\n$x$\")" (object ["text" .= text])
        pure ()
    , testCase "a template with an error" $ do
        result <- try (Typst.pdf compiler "#panic()" (object []))
        case result of
          Left (Refused _) -> pure ()
          other -> assertFailure ("expected a refusal: " <> show (LazyBytes.length <$> other))
    , testCase "a font that is missing is told at the start" $ do
        result <- try (Typst.start binary (fonts <> "/none"))
        either (@?= MissingFont "Inter") (const (assertFailure "it started")) result
    ]
 where
  monthOf content = Document.ofMonth today labels march content goals
  draws document = do
    content <- Typst.pdf compiler template (document :: Document)
    assertBool "it is a PDF" ("%PDF-" `LazyBytes.isPrefixOf` content)

  emptyHistory = History{months = [], summary = emptyMonth.summary, spending = [], count = 0}

  holds :: LazyByteString -> Assertion
  holds condition =
    void (Typst.pdf compiler (template <> "#context assert(" <> condition <> ")") (monthOf busyMonth))
  sameWidth written drawn = holds ("measure(\"" <> utf8 written <> "\").width == measure(\"" <> utf8 drawn <> "\").width")
  utf8 = LazyBytes.fromStrict . encodeUtf8
  emoji =
    [ ("Bolo 🎂", "Bolo")
    , ("Bolo 🎂 de festa", "Bolo de festa")
    , ("Família 👨\x200D👩\x200D👧 e ❤️ 👍🏽 🇧🇷", "Família e")
    , ("Nota 10 # * © ™ 1ª", "Nota 10 # * © ™ 1ª")
    ]
