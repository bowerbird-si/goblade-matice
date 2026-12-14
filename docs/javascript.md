# JavaScript

Use the upstream Matice npm helper with the object exported by goblade-matice. It reads the same three fields that genl/matice supplies.

```sh
npm install matice@1.2.0
```

Put `@translations` in the layout before the application bundle. The classic script declares a
global lexical binding named `Matice` with `locale`, `fallbackLocale`, and `translations`.
The helper resolves that binding when it translates.

```js
import { trans } from "matice";

trans("auth.failed");
```

For the generated-file flow, import the module and expose it before calling the helper.

```js
import { Matice } from "./matice_translations.js";
import { trans } from "matice";

window.Matice = Matice;
trans("auth.failed");
```

The npm helper supplies `trans`, `__`, `transChoice`, `setLocale`, `getLocale` and `locales`.
Use a bundler to import it. The upstream browser bundle loaded as a classic script provides
no global translation helper. See the upstream usage examples for placeholder and pluralization
options. [genl/matice](https://github.com/GENL/matice)
