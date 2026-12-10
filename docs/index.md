---
layout: home

hero:
  name: Passkeys for Laravel Go
  text: Sign in without passwords
  tagline: Let your users sign in with Face ID, Touch ID, Windows Hello, or a security key, using the same JavaScript client as Laravel's PHP passkeys package.
  image:
    src: /hero.webp
    alt: Passkeys for Laravel Go
  actions:
    - theme: brand
      text: Get started
      link: /getting-started/installation
    - theme: alt
      text: Overview
      link: /overview
    - theme: alt
      text: Coming from PHP
      link: /reference/coming-from-php

features:
  - title: One line to install
    details: List passkeys.New[models.User]() in your packages. It adds the passkeys table, the routes, and the confirmation middleware.
  - title: Works with @laravel/passkeys
    details: The same paths, route names, JSON responses, and error messages as laravel/passkeys-server, so the official React, Vue, and Svelte helpers work unchanged.
  - title: Confirmation built in
    details: Adding and deleting passkeys needs a recent confirmation, by passkey or by your own password check, as Laravel's password.confirm does.
  - title: Shares the PHP database
    details: Passkeys and user handles match the PHP package byte for byte, so a Go and a PHP application can read the same passkeys table.
  - title: Typed settings
    details: PASSKEYS_ environment variables for the deployment, and a Go configure function for routes, throttling, middleware, and responses.
  - title: Events and a service API
    details: Listen for Registered, Verified, and Deleted, or run the ceremonies from your own handlers with passkeys.From.
---
