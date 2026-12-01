# Unpublished candidate: release URLs must be verified before distribution.
require "json"

class Aivact < Formula
  desc "Verify agent data changes against explicit contracts"
  homepage "https://github.com/Aivact/Aivact"
  version "0.1.0-alpha.2"
  license "Apache-2.0"
  on_macos do
    on_arm do
      url "https://github.com/Aivact/Aivact/releases/download/v0.1.0-alpha.2/aivact_0.1.0-alpha.2_darwin_arm64.tar.gz"
      sha256 "112671190b0f2c4d98f5395907f0e2e22bc1f0063826ad755b96ec46a743f524"
    end
    on_intel do
      url "https://github.com/Aivact/Aivact/releases/download/v0.1.0-alpha.2/aivact_0.1.0-alpha.2_darwin_amd64.tar.gz"
      sha256 "b3fe907919628c9d10a4a5a22e68534e5ee77299d652572b3deac9fc9ea1b323"
    end
  end
  on_linux do
    on_arm do
      url "https://github.com/Aivact/Aivact/releases/download/v0.1.0-alpha.2/aivact_0.1.0-alpha.2_linux_arm64.tar.gz"
      sha256 "81ce1400167f5f883d8bae277ffd8a0144f93d431df33532eab67a32e3288837"
    end
    on_intel do
      url "https://github.com/Aivact/Aivact/releases/download/v0.1.0-alpha.2/aivact_0.1.0-alpha.2_linux_amd64.tar.gz"
      sha256 "e95bcd4b7b84b0ed90f7ebbbb90c6c20324918a364c1bd47d20ea992909abccf"
    end
  end
  def install
    bin.install "aivact", "aivact-api", "aivact-mcp", "aivact-control"
    pkgshare.install "LICENSES", "THIRD_PARTY_NOTICES.md", "dependencies.json", "NOTICE"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/aivact --version")
    (testpath/"products.csv").write("id,price\nP001,10.00\n")
    config = {root: ".", state: "state", sources: {products: {kind: "csv", path: "products.csv"}}, recipes: {change: {source: "products", key: "id", updates: {P001: {price: "12.00"}}}}}
    (testpath/"config.json").write(JSON.generate(config))
    task = JSON.parse(shell_output("#{bin}/aivact --config #{testpath}/config.json prepare change"))["task_id"]
    assert_equal "failed", JSON.parse(shell_output("#{bin}/aivact --config #{testpath}/config.json verify #{task}", 1))["status"]
    File.write(testpath/"products.csv", "id,price\nP001,12.00\n")
    assert_equal "passed", JSON.parse(shell_output("#{bin}/aivact --config #{testpath}/config.json verify #{task}"))["status"]
    File.delete(testpath/"products.csv")
    assert_equal "unknown", JSON.parse(shell_output("#{bin}/aivact --config #{testpath}/config.json verify #{task}", 2))["status"]
  end
end
