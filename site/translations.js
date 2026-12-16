// Keys match the dotted paths in data-i18n, data-i18n-placeholder and
// data-i18n-aria-label. Use plain text and keep named slots such as {author}
// in the sentence. The corresponding links and code stay in index.html.
const T = {
  en: {
    title: "Buriyani Language: a high-level language, slow cooked in Go",
    nav: {
      main: "Main",
      language: "Switch to Sinhala (සිංහල)",
      playground: "Playground",
      syntax: "Syntax",
      comparison: "High-level?",
      layers: "How it runs",
      faq: "FAQ",
      install: "Install",
      contribute: "Contribute"
    },
    hero: {
      badge: "Parody language, real interpreter",
      title: "A high-level language, slow cooked in Go.",
      intro: "Buriyani has variables, recipes (functions), plates (lists), menus (maps) and a garbage collector. Write it below and press Kanna to run it right in your browser."
    },
    playground: {
      examples: "Examples",
      editor: "Buriyani code editor",
      copy: "Copy",
      copied: "Copied",
      copyManually: "Select and copy",
      reset: "Reset",
      run: "Kanna ▶",
      input: "Input for ahanna()",
      inputHint: "one answer per line",
      inputPlaceholder: "Answers go here, one per line",
      output: "Output",
      warming: "Pot eka heat wenawa…",
      runHint: "Press Kanna ▶ (or Ctrl + Enter) to run.",
      note: "Runs entirely in your browser: the Go interpreter is compiled to WebAssembly. Prices in the examples are made up."
    },
    syntax: {
      title: "The menu",
      intro: "Every keyword, with what it means and what you would write in other languages.",
      meaning: "Meaning",
      otherLanguages: "Other languages"
    },
    builtins: {
      title: "Built-in recipes"
    },
    errors: {
      title: "Errors that tell you what got burnt",
      intro: "Every error names the line and explains the problem in Singlish."
    },
    comparison: {
      title: "Is Buriyani high-level? Yes, by design.",
      intro: "A high-level language hides the machine from you. Same program, two kitchens: add up some plates and print the total.",
      buriyaniLines: "6 lines",
      cppLines: "12 lines",
      memory: "No memory management",
      memoryInfo: "No pointers, malloc or free. Go's garbage collector cleans the plates.",
      types: "Dynamic types",
      typesInfo: "{declaration} then {assignment} is fine.",
      structures: "Built-in data structures",
      structuresInfo: "Lists, maps and strings out of the box.",
      recipes: "First-class recipes",
      recipesInfo: "Functions are values, with closures and recursion.",
      compile: "No compile step",
      compileInfo: "A tree-walking interpreter runs your code directly.",
      platforms: "Runs anywhere",
      platformsInfo: "Terminal CLI or the browser, from one Go codebase.",
      summary: "C++ is longer here because it gives you control: exact types, memory and speed. That is why game engines and trading systems use it. High-level and low-level are different tools, not different levels of skill."
    },
    layers: {
      title: "How Buriyani runs: layer by layer, like a good dum",
      intro: "From the top layer you write, down to the bottom layer the CPU understands.",
      source: "Your .bry code",
      highest: "highest",
      interpreter: "Buriyani interpreter",
      interpreterInfo: "Lexer, parser and tree-walking evaluator, written in Go",
      wasmInfo: "Compiled with {flags}",
      bytecode: "bytecode",
      browser: "Browser engine",
      browserInfo: "For example V8 in Chrome, written in C++",
      machine: "Machine code",
      machineInfo: "Instructions your CPU actually runs",
      lowest: "lowest",
      quote: "Every high-level language sits on low-level layers. That's not basic. That's the foundation."
    },
    benchmarks: {
      title: "Benchmarks (very scientific)",
      intro: "We measured what matters.",
      note: "These are jokes, not measurements. For real speed, use C++. For lunch, use buriyani."
    },
    faq: {
      title: "Frequently asked at the counter"
    },
    roadmap: {
      title: "Roadmap"
    },
    install: {
      title: "Cook it in your terminal",
      intro: "The same interpreter ships as a CLI. Save your code as a .bry file and run it.",
      requirements: "Needs Go 1.22 or newer. Source code, issues and pull requests: {repository}"
    },
    contribute: {
      title: "Come cook with us",
      intro: "Buriyani is open source and the kitchen is open. New keywords, built-in recipes, better errors, editor support: feature ideas are welcome, and so are pull requests.",
      feature: "Suggest a feature",
      featureInfo: "Got an idea for a keyword or a recipe? Open an issue and tell us what you would like on the menu.",
      openIssue: "Open an issue →",
      code: "Contribute code",
      codeInfo: "Fork the repo, run {command}, and send a pull request. First-timers are welcome.",
      guide: "Read the guide →",
      bug: "Report a burnt pot",
      bugInfo: "Found a bug or a confusing error? Share the code that broke it.",
      report: "Report a bug →"
    },
    footer: {
      summary: "Buriyani is written in Go, compiled to WebAssembly, and run by a browser engine written in C++.",
      credit: 'A parody language by {author}. Not affiliated with any restaurant. No chickens were harmed during compilation. Draft v0.1 "Chicken Dum".'
    }
  },
  // Untranslated keys fall back to the matching English entry.
  si: {
    nav: {
      main: "ප්‍රධාන මෙනුව",
      language: "English වලට මාරු වෙමු",
      playground: "කෝඩ් ලියමු",
      syntax: "මෙනුව",
      comparison: "හයි ලෙවල්ද?",
      layers: "වැඩ කරන හැටි",
      faq: "ප්‍රශ්න",
      install: "ඉන්ස්ටෝල්",
      contribute: "එකට උයමු"
    },
    playground: {
      examples: "උදාහරණ",
      editor: "Buriyani කෝඩ් ලියන තැන",
      copy: "කොපි කරන්න",
      copied: "ඔන්න කොපි වුණා!",
      copyManually: "තෝරලා කොපි කරන්න",
      reset: "ආයෙ මුලට",
      run: "කන්න ▶",
      input: "ahanna() ඇහුවොත්?",
      inputHint: "පේළියකට උත්තරයක්",
      inputPlaceholder: "උත්තර ටික මෙතන ලියන්න, පේළියකට එක ගානේ",
      output: "රිසල්ට් එක",
      warming: "ඔන්න හට්ටිය රත් වෙනවා…",
      runHint: "බඩගිනිද? ‘කන්න ▶’ ඔබන්න. Ctrl + Enter වුණත් හරි!",
      note: "Go වලින් ලියපු ඉන්ටර්ප්‍රිටර් එක WebAssembly වලට කම්පයිල් කරලා තියෙන නිසා උයන වැඩ ඔක්කොම වෙන්නේ ඔයාගේ බ්‍රවුසරේමයි. උදාහරණවල ගණන් නම් අපි හිතලා දාපු ඒවා. ඒ ගණන්වලට බුරියානි ඉල්ලන්න එපා!"
    }
  }
};

function resolveTranslation(key, lang = document.documentElement.lang) {
  const path = key.split(".");
  const lookup = messages => path.reduce((value, part) => value?.[part], messages);
  const message = lookup(T[lang]);
  return message == null ? { lang: "en", message: lookup(T.en) } : { lang, message };
}

function t(key, lang) {
  return resolveTranslation(key, lang).message;
}

const languagePicker = document.querySelector("nav .language");

function applyTranslations(lang) {
  document.documentElement.lang = Object.hasOwn(T, lang) ? lang : "en";

  for (const el of document.querySelectorAll("[data-i18n]")) {
    const { lang: textLang, message } = resolveTranslation(el.dataset.i18n);
    if (typeof message !== "string") continue;
    // Keep English fallback text in its own language for typography and screen readers.
    el.lang = textLang;
    if (!el.childElementCount) {
      el.textContent = message;
      continue;
    }

    // Reuse the original nodes so translators can reorder links and inline code
    // without supplying HTML. Leave the sentence intact if a slot is missing.
    const slots = new Map(Array.from(el.children, child => [`{${child.dataset.i18nSlot}}`, child]));
    const parts = message.split(/(\{\w+\})/g);
    if ([...slots.keys()].every(slot => parts.includes(slot))) {
      el.replaceChildren(...parts.map(part => slots.get(part) ?? part));
    }
  }

  for (const attr of ["placeholder", "aria-label"]) {
    const binding = "data-i18n-" + attr;
    for (const el of document.querySelectorAll(`[${binding}]`)) {
      const message = t(el.getAttribute(binding));
      if (typeof message === "string") el.setAttribute(attr, message);
    }
  }
}

let savedLanguage = "en";
try {
  savedLanguage = localStorage.getItem("bry-lang");
} catch {
  // Storage is optional. Visitors can still switch languages on this page.
}
applyTranslations(savedLanguage);

languagePicker.addEventListener("click", () => {
  const next = document.documentElement.lang === "si" ? "en" : "si";
  applyTranslations(next);
  try {
    localStorage.setItem("bry-lang", next);
  } catch {
    // Keep the selection even if the browser won't save it.
  }
});
languagePicker.hidden = false;
