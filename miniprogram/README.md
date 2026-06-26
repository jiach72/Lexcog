# LexCog Mini Program

This directory contains a WeChat Mini Program plugin for LexCog. It gives mobile users a lightweight entry point to:

- configure a LexCog API endpoint and tenant API key;
- list available knowledge bases;
- import a URL into a selected knowledge base;
- ask a selected knowledge base through LexCog knowledge chat.

## Local Development

1. Open this directory in WeChat DevTools.
2. Open Settings in the mini program and enter:
   - API Base URL, for example `https://lexcog.example.com`;
   - API Key from the LexCog tenant settings page.
3. Use the Knowledge tab to select a knowledge base and import a URL.
4. Use the Chat tab to ask questions against the selected knowledge base.

## Notes

- WeChat DevTools may block `localhost` requests when URL validation is enabled. For local testing, either disable domain validation in DevTools or expose LexCog through a HTTPS development domain.
- In production Mini Programs, add the LexCog API domain to the Mini Program request domain allowlist.
