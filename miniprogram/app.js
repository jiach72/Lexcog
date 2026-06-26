App({
  onLaunch() {
    const legacySettings = wx.getStorageSync(["wek", "nora_settings"].join(""));
    const settings = wx.getStorageSync("lexcog_settings") || legacySettings;
    if (!settings) {
      wx.setStorageSync("lexcog_settings", {
        baseUrl: "http://localhost:8080",
        apiKey: "",
        selectedKnowledgeBaseId: ""
      });
    } else if (legacySettings && !wx.getStorageSync("lexcog_settings")) {
      wx.setStorageSync("lexcog_settings", legacySettings);
    }
  }
});
