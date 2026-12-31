-- | Turns a template and its data into a PDF, with the program Typst.
module FinTrack.Reporting.Typst
  ( Compiler
  , start
  , pdf
  , Failure (..)
  )
where

import Control.Concurrent (getNumCapabilities)
import Control.Concurrent.STM (TVar, atomically, check, modifyTVar', newTVarIO, readTVar)
import Control.Exception (Exception (..), bracket_, throwIO)
import Control.Monad (unless)
import Data.Aeson (ToJSON, encode)
import Data.ByteString.Lazy (LazyByteString)
import Data.ByteString.Lazy qualified as LazyBytes
import Data.ByteString.Lazy.Char8 qualified as LazyChars
import Data.Foldable (for_)
import Data.Text (Text)
import Data.Text qualified as Text
import Data.Text.Encoding (decodeUtf8Lenient)
import Data.Text.Lazy qualified as LazyText
import Data.Text.Lazy.Encoding qualified as LazyText
import System.Exit (ExitCode (..))
import System.Process.Typed (byteStringInput, proc, readProcess, setEnv, setStdin)
import System.Timeout (timeout)

-- | Runs Typst, one document per core at the same time.
data Compiler = Compiler
  { binary :: Text
  , fonts :: Text
  , free :: TVar Int
  -- ^ how many documents may start now
  }

-- | Why there is no document.
data Failure
  = -- | nobody finished in time to let this document start
    Busy
  | -- | a font that the reports need is not in the directory
    MissingFont Text
  | -- | Typst refused, and this is the start of what it said
    Refused Text
  | -- | Typst took too long
    TooSlow
  deriving stock (Eq, Show)

instance Exception Failure where
  displayException = \case
    Busy -> "too many documents at once"
    MissingFont family -> Text.unpack ("the font " <> family <> " is missing")
    Refused message -> Text.unpack ("Typst failed: " <> message)
    TooSlow -> "Typst took too long"

-- | Checks that Typst runs and that it finds the fonts of the design system. It would
-- replace a missing one in silence.
start
  :: Text
  -- ^ where the program is
  -> Text
  -- ^ the directory of the fonts
  -> IO Compiler
start binary fonts = do
  free <- getNumCapabilities >>= newTVarIO
  let compiler = Compiler{binary, fonts, free}
  listed <- run compiler ["fonts"] ""
  let found = map Text.strip (Text.lines (decodeUtf8Lenient (LazyBytes.toStrict listed)))
  for_ families $ \family -> unless (family `elem` found) (throwIO (MissingFont family))
  pure compiler
 where
  families = ["Inter", "JetBrains Mono", "Playfair Display"]

-- | Draws a document. The template reads the data from the name @data@, and nothing
-- touches the disk. It throws a 'Failure'.
pdf
  :: (ToJSON content)
  => Compiler
  -> LazyByteString
  -- ^ the template
  -> content
  -> IO LazyByteString
pdf compiler template content =
  inTurn compiler (run compiler ["compile", "--format", "pdf", "-", "-"] source)
 where
  source = "#let data = json(bytes(" <> quoted (encode content) <> "))\n" <> template

inTurn :: Compiler -> IO a -> IO a
inTurn compiler = bracket_ takePlace leavePlace
 where
  takePlace = timeout waitLimit (atomically takeOne) >>= maybe (throwIO Busy) pure
  takeOne = do
    free <- readTVar compiler.free
    check (free > 0)
    modifyTVar' compiler.free (subtract 1)
  leavePlace = atomically (modifyTVar' compiler.free (+ 1))
  waitLimit = 10 * microsecondsInSecond

-- | Runs a command of Typst. It sees no variable of this service.
run :: Compiler -> [Text] -> LazyByteString -> IO LazyByteString
run compiler arguments input = do
  result <- timeout compileLimit (readProcess command)
  case result of
    Nothing -> throwIO TooSlow
    Just (ExitSuccess, output, _) -> pure output
    Just (ExitFailure _, _, problem) -> throwIO (Refused (beginning problem))
 where
  command =
    setEnv []
      . setStdin (byteStringInput input)
      $ proc (Text.unpack compiler.binary) (map Text.unpack (arguments <> fontOptions))
  fontOptions = ["--font-path", compiler.fonts, "--ignore-system-fonts", "--ignore-embedded-fonts"]
  compileLimit = 20 * microsecondsInSecond
  -- The rest could repeat the data of a person.
  beginning = LazyText.toStrict . LazyText.decodeUtf8With (\_ _ -> Just '?') . LazyBytes.take 300

microsecondsInSecond :: Int
microsecondsInSecond = 1_000_000

-- | Writes a text of Typst. JSON has no raw line break, so only these two letters have a
-- meaning.
quoted :: LazyByteString -> LazyByteString
quoted text = "\"" <> LazyChars.concatMap escaped text <> "\""
 where
  escaped = \case
    '\\' -> "\\\\"
    '"' -> "\\\""
    letter -> LazyChars.singleton letter
