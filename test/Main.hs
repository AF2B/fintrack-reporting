-- | Checks what the reports say, and draws them with the real Typst.
module Main (main) where

import Data.Maybe (fromMaybe)
import Data.Text qualified as Text
import FinTrack.Reporting.DocumentTest qualified
import FinTrack.Reporting.ServiceTest qualified
import FinTrack.Reporting.Typst qualified as Typst
import FinTrack.Reporting.TypstTest qualified
import System.Environment (lookupEnv)
import Test.Tasty (defaultMain, testGroup)

main :: IO ()
main = do
  binary <- setting "TYPST_BINARY" "bin/typst"
  fonts <- setting "FONTS_DIR" "fonts"
  compiler <- Typst.start binary fonts
  service <- FinTrack.Reporting.ServiceTest.tests compiler
  defaultMain $
    testGroup
      "fintrack-reporting"
      [ FinTrack.Reporting.DocumentTest.tests
      , FinTrack.Reporting.TypstTest.tests binary fonts compiler
      , service
      ]
 where
  setting name fallback = Text.pack . fromMaybe fallback <$> lookupEnv name
