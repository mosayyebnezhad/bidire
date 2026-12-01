
class Bidire < Formula
  desc "A simple and easy-to-use in-memory database"
  homepage "https://github.com/mosayyebnezhad/bidire"
  version "0.1.0"

  url "https://github.com/mosayyebnezhad/bidire/releases/download/v0.1.0/bidire_0.1.0_darwin_arm64.tar.gz"
  sha256 "3305d1b9840850ac352e01a57e661693d238fb3d1268687b709c7b1ac9e539b1"

  def install
    odie "Bidire currently supports Apple Silicon only" unless Hardware::CPU.arm?

    bin.install "bidire"
  end

  test do
    assert_predicate bin/"bidire", :executable?
  end
end
