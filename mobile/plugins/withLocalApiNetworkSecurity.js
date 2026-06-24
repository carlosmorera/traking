const fs = require("node:fs/promises");
const path = require("node:path");
const {
  AndroidConfig,
  withAndroidManifest,
  withDangerousMod
} = require("expo/config-plugins");

const NETWORK_SECURITY_RESOURCE = `<?xml version="1.0" encoding="utf-8"?>
<network-security-config>
  <base-config cleartextTrafficPermitted="true" />
  <domain-config cleartextTrafficPermitted="true">
    <domain includeSubdomains="false">localhost</domain>
    <domain includeSubdomains="false">127.0.0.1</domain>
  </domain-config>
</network-security-config>
`;

/**
 * Allows local validation builds to reach a developer backend through either
 * `adb reverse tcp:8080 tcp:8080` or a LAN HTTP endpoint. Production builds
 * should point to HTTPS endpoints and can replace this plugin with a stricter
 * network security profile.
 */
module.exports = function withLocalApiNetworkSecurity(config) {
  config = withAndroidManifest(config, (manifestConfig) => {
    const application = AndroidConfig.Manifest.getMainApplicationOrThrow(
      manifestConfig.modResults
    );
    application.$["android:networkSecurityConfig"] =
      "@xml/network_security_config";
    return manifestConfig;
  });

  return withDangerousMod(config, [
    "android",
    async (dangerousConfig) => {
      const resourceDirectory = path.join(
        dangerousConfig.modRequest.platformProjectRoot,
        "app",
        "src",
        "main",
        "res",
        "xml"
      );
      await fs.mkdir(resourceDirectory, { recursive: true });
      await fs.writeFile(
        path.join(resourceDirectory, "network_security_config.xml"),
        NETWORK_SECURITY_RESOURCE,
        "utf8"
      );
      return dangerousConfig;
    }
  ]);
};
