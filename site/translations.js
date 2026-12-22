// Keys match the dotted paths in data-i18n, data-i18n-placeholder and
// data-i18n-aria-label. Use plain text and keep named slots such as {author}
// in the sentence. The corresponding links and code stay in index.html.
// {value} stands for a live number, download size or HTTP status.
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
      ready: "Ready. Bath lesthi.",
      loadFailed: "Could not load",
      missingScript: "wasm_exec.js did not load",
      downloadFailed: "Could not download buriyani.wasm (HTTP {value})",
      startFailed: "The interpreter did not start.",
      noOutput: "(no output)",
      served: "Served hot in {value} ms",
      burnt: "Burnt in {value} ms",
      chef: "Chef's tip:",
      runHint: "Press Kanna ▶ (or Ctrl + Enter) to run.",
      note: "Runs entirely in your browser: the Go interpreter is compiled to WebAssembly. Prices in the examples are made up."
    },
    examples: {
      Hello: "Hello",
      Order: "Order",
      Recipes: "Recipes",
      Menu: "Menu",
      Ahanna: "Ahanna",
      Dessert: "Dessert",
      Errors: "Errors"
    },
    loading: {
      rice: "Soaking the basmati… {value} MB",
      marinade: "Marinating the AST… {value} MB",
      onions: "Frying the onions… {value} MB",
      seal: "Sealing the dum… {value} MB",
      heat: "Pot eka heat wenawa… {value} MB"
    },
    tips: {
      line: "Read the line number first. The chef always says where it burnt.",
      braces: "Every { needs a }. Like every buriyani needs a raita.",
      declare: "Declare with bath before you use it. You can't eat rice you didn't cook.",
      cpp: "Even C++ programmers get errors. They just get longer ones."
    },
    syntax: {
      title: "The menu",
      intro: "Every keyword, with what it means and what you would write in other languages.",
      meaning: "Meaning",
      otherLanguages: "Other languages",
      program: "Open and seal the pot",
      programBounds: "program start / end",
      bath: "Rice: declare a variable",
      assign: "Change a value",
      kanna: "Eat: print to output",
      ahanna: "Ask: read a line of input",
      nam: "If / otherwise",
      elseIf: "Otherwise if",
      badagini_nam: "While hungry: loop",
      hama: "For every item",
      loopControl: "Stomach full / one more",
      recipe: "A recipe that serves a value",
      literals: "Yes / no / empty plate",
      collections: "Pingana (plate) / menu",
      comment: "Notes for the cook"
    },
    builtins: {
      title: "Built-in recipes",
      ahanna: "reads one line of input; the prompt is optional",
      dhiga: "length",
      ekathu: "append",
      wargaya: "type name",
      wachana: "to string",
      ganan: "to number",
      yathuru: "map keys",
      bill: "adds the 10% service charge, as always",
      wattalappan: "dessert (easter egg)"
    },
    errors: {
      title: "Errors that tell you what got burnt",
      intro: "Every error names the line and explains the problem in Singlish.",
      BathPichchilaError: "The rice got burnt: a syntax error, like a missing } or quote.",
      IngredientMissingError: "You used a name that was never declared with bath.",
      KukulBathMixError: "Type error: you tried to mix things that don't go together.",
      HisPinganaError: "Empty plate: division by zero or an index past the end.",
      PotOverflowError: "An endless loop or recursion with no base case.",
      RecipeError: "A recipe got the wrong number of ingredients (arguments).",
      DoubleBathError: "The same name was declared twice with bath in one block.",
      AhannaError: "ahanna() could not get an answer: no input was given, or a line was over 1 MiB."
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
      note: "These are jokes, not measurements. For real speed, use C++. For lunch, use buriyani.",
      speed: "Raw speed",
      speedCpp: "fast",
      speedBry: "lunch pace",
      speedCaption: "C++ wins. We are not even close. Respect.",
      aroma: "Aroma",
      aromaCpp: "none",
      aromaBry: "strong",
      aromaCaption: "Measured from the next desk.",
      lines: "Lines for hello world",
      linesCpp: "5 lines",
      linesBry: "3 lines",
      linesCaption: "Shorter is not better. It is just shorter.",
      paper: "Runs on paper",
      paperCpp: "no",
      paperBry: "no",
      paperCaption: "A tie. Code needs a computer. Every language agrees."
    },
    faq: {
      title: "Frequently asked at the counter",
      realQuestion: "Is Buriyani a real programming language?",
      realAnswer: "Yes and no. The lexer, parser and interpreter are real and written in Go. The keywords are the joke.",
      beginnerQuestion: "Is Buriyani entry level?",
      beginnerAnswer: "Every language is entry level on your first day. What you build with it decides the level.",
      paperQuestion: "Can I write Buriyani on paper?",
      paperAnswer: "You can write it. Running it needs a computer, the same as every other language.",
      ahannaQuestion: "How does ahanna() get answers in the playground?",
      ahannaAnswer: "Type them in the Input box, one per line, before you press Kanna. Each answer shows up after its question in the output. In the terminal, ahanna() asks you live or reads piped input. When the answers run out, it gives his_pingana.",
      flavoursQuestion: "Chicken or mutton?",
      flavoursAnswer: "Both are valid. Egg compiles too. Vegetable buriyani is planned for v0.4.",
      productionQuestion: "Is it production ready?",
      productionAnswer: "Only for production of lunch.",
      internsQuestion: "Can interns ship Buriyani code straight to production?",
      internsAnswer: "No. Every pot gets tasted by a senior chef before it leaves the kitchen. Same rule in every language: interns write code, senior engineers review it, then it ships. If unreviewed code burns in production, the process failed, not the intern.",
      goQuestion: "Why Go?",
      goAnswer: "Fast builds, a garbage collector, and it compiles to WebAssembly so the whole thing runs in your browser. Also, the chef likes Go."
    },
    roadmap: {
      title: "Roadmap",
      now: "Now",
      chicken: "Variables, recipes, plates, menus, errors.",
      next: "Next",
      mutton: "Modules. Takes longer to cook, as expected.",
      later: "Later",
      lamprais: "Async, wrapped in a banana leaf.",
      someday: "Someday",
      kottu: "Concurrency. You will hear it before you see it."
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
    title: "Buriyani | Go වලින් හිමීට උයපු හයි ලෙවල් ලැන්ග්වේජ් එකක්",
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
    hero: {
      badge: "විහිළුවට හැදුවට ඇත්තටම වැඩ!",
      title: "Go වලින් හිමීට උයපු හයි ලෙවල් ලැන්ග්වේජ් එකක්.",
      intro: "Buriyani වල වේරියබල්, රෙසිපි (functions), පිඟන් (lists), මෙනු (maps) ඔක්කොම තියෙනවා. කාලා ඉවර වුණාම පිඟන් හෝදන්න garbage collector කෙනෙකුත් ඉන්නවා! පහළින් කෝඩ් එක ලියලා ‘කන්න ▶’ ඔබන්න. ඔයාගේ බ්‍රවුසරේම රන් වෙනවා."
    },
    playground: {
      examples: "උදාහරණ",
      editor: "Buriyani කෝඩ් ලියන තැන",
      copy: "කොපි කරන්න",
      copied: "ඔන්න කොපි වුණා!",
      copyManually: "තෝරලා කොපි කරන්න",
      reset: "Reset කරන්න",
      run: "කන්න ▶",
      input: "ahanna() එකට ඉන්පුට්",
      inputHint: "පේළියකට උත්තරයක්",
      inputPlaceholder: "උත්තර ටික මෙතන ලියන්න, පේළියකට එක ගානේ",
      output: "රිසල්ට් එක",
      warming: "ඔන්න හට්ටිය රත් වෙනවා…",
      ready: "බත් ලෑස්තියි! දැන් කන්න පුළුවන්.",
      loadFailed: "ලෝඩ් කරගන්න බැරි වුණා",
      missingScript: "wasm_exec.js ලෝඩ් වුණේ නෑ.",
      downloadFailed: "buriyani.wasm බාගන්න බැරි වුණා (HTTP {value})",
      startFailed: "ඉන්ටර්ප්‍රිටර් එක පටන් ගත්තේ නෑ.",
      noOutput: "(මේ පාර ප්‍රින්ට් කරන්න දෙයක් නෑ)",
      served: "{value} ms කින් උණු උණුවෙම බෙදුවා!",
      burnt: "{value} ms කින් අඩිය ඇල්ලුවා!",
      chef: "කෝකියාගෙන් පොඩි ටිප් එකක්!",
      runHint: "බඩගිනිද? ‘කන්න ▶’ ඔබන්න. Ctrl + Enter වුණත් හරි!",
      note: "Go වලින් ලියපු ඉන්ටර්ප්‍රිටර් එක WebAssembly වලට කම්පයිල් කරලා තියෙන නිසා උයන වැඩ ඔක්කොම වෙන්නේ ඔයාගේ බ්‍රවුසරේමයි. උදාහරණවල ගණන් නම් අපි හිතලා දාපු ඒවා. ඒ ගණන්වලට බුරියානි ඉල්ලන්න එපා!"
    },
    examples: {
      Hello: "ආයුබෝවන්",
      Order: "ඕඩරේ",
      Recipes: "රෙසිපි",
      Menu: "මෙනුව",
      Ahanna: "අහන්න",
      Dessert: "අතුරුපස",
      Errors: "එරර්ස්"
    },
    loading: {
      rice: "බාස්මතී හාල් පෙඟෙන්න දානවා… {value} MB",
      marinade: "AST එකට තුනපහ අතගානවා… {value} MB",
      onions: "ලූනු බදිනවා… {value} MB",
      seal: "දම් එකට හට්ටිය වහනවා… {value} MB",
      heat: "ඔන්න හට්ටිය රත් වෙනවා… {value} MB"
    },
    tips: {
      line: "මුලින්ම පේළි අංකය බලන්න. අඩිය ඇල්ලුවේ කොතැනද කියලා කෝකියා කියනවානේ!",
      braces: "හැම { එකකටම } එකක් ඕනෙ. බුරියානියට රයිතා ඕනෙ වගේමයි!",
      declare: "පාවිච්චි කරන්න කලින් bath දාලා වේරියබල් එක හදන්න. උයන්න කලින් බත් කන්න බෑනේ!",
      cpp: "C++ ලියන අයටත් එරර් එනවා. ඒ අයට එන ඒවා තව දිගයි!"
    },
    syntax: {
      title: "අද මෙනුව",
      intro: "එක එක කීවර්ඩ් එකෙන් මොකද වෙන්නේ? ඒ වැඩේම වෙන භාෂාවකින් ලියන්නේ කොහොමද? ඔන්න ඔක්කොම එක තැනක.",
      meaning: "මොකද වෙන්නේ?",
      otherLanguages: "වෙන භාෂාවල",
      program: "හට්ටිය අරිමු, අන්තිමට වහමු",
      programBounds: "ප්‍රෝග්‍රෑම් එකේ මුල / අග",
      bath: "බත් බෙදමු! අලුත් වේරියබල් එකක් හදමු",
      assign: "තියෙන අගය වෙනස් කරමු",
      kanna: "කන්න ලෑස්තියි! රිසල්ට් එක ප්‍රින්ට් කරමු",
      ahanna: "ප්‍රශ්නයක් අහලා උත්තරේ පේළියක් බැගින් කියවමු",
      nam: "එහෙම නම් මේක කරමු, නැත්නම් අනිත් එක",
      elseIf: "එහෙම නැත්නම් මේකත් බලමු",
      badagini_nam: "බඩගිනි තියෙනකල් ආයෙ ආයෙ කරමු",
      hama: "හැම එකකටම එක පාර ගානේ කරමු",
      loopControl: "බඩ පිරුණා, ලූප් එක නවත්තමු / තව එකක්, ඊළඟ වටයට යමු",
      recipe: "අගයක් බෙදලා දෙන රෙසිපියක් හදමු",
      literals: "ඔව් / නෑ / හිස් පිඟාන",
      collections: "පිඟානක් (ලිස්ට් එකක්) / මෙනුවක් (මැප් එකක්)",
      comment: "කෝකියාට ලියලා තියෙන සටහන්"
    },
    builtins: {
      title: "කලින්ම හදලා තියෙන රෙසිපි",
      ahanna: "එක පේළියක් කියවනවා. ප්‍රශ්නයක් අහන්නම ඕනෙ නෑ",
      dhiga: "දිග කීයද කියලා බලනවා",
      ekathu: "ලිස්ට් එකේ අගට තව එකක් එකතු කරනවා",
      wargaya: "ටයිප් එකේ නම කියනවා",
      wachana: "ස්ට්‍රිං එකකට හරවනවා",
      ganan: "සංඛ්‍යාවකට හරවනවා",
      yathuru: "මැප් එකේ යතුරු ටික දෙනවා",
      bill: "පුරුදු විදිහටම 10% සර්විස් චාජ් එකත් එකතු කරනවා",
      wattalappan: "කාලා ඉවරද? මෙන්න හංගපු අතුරුපස!"
    },
    errors: {
      title: "අඩිය ඇල්ලුවේ කොතැනද?",
      intro: "හැම එරර් එකකම පේළි අංකයත් එක්ක වැරදුණේ මොකක්ද කියලා සිංග්ලිෂ්වලින්ම කියනවා.",
      BathPichchilaError: "බත අඩිය ඇල්ලුවා! කෝඩ් එකේ සින්ටැක්ස් වැරැද්දක්. } හරි quote ලකුණක් හරි මඟ හැරුණද බලන්න.",
      IngredientMissingError: "ඔය නමින් වේරියබල් එකක් තාම හදලා නෑ. මුලින්ම bath දාලා ඒක හදමු.",
      KukulBathMixError: "ඔය දෙක එකට අනන්න බෑ! එකිනෙකට ගැළපෙන්නේ නැති ටයිප් දෙකක් මිශ්‍ර කරන්න හදලා.",
      HisPinganaError: "පිඟාන හිස්! බින්දුවෙන් බෙදන්න හැදුවද? නැත්නම් ලිස්ට් එකේ අන්තිම තැනත් පහු කරලා අගයක් හෙව්වද?",
      PotOverflowError: "හට්ටිය උතුරනවා! ලූප් එක නවතින්නේ නැද්ද? නැත්නම් රෙසිපියක් ඇතුළෙන් ඒකම දිගටම කෝල් කරනවද?",
      RecipeError: "රෙසිපියට දාපු අඩුමකුඩුම ගාණ වැරදිලා! දුන්නු arguments වැඩිද අඩුද බලන්න.",
      DoubleBathError: "එකම බ්ලොක් එකේ එකම නමට දෙපාරක් bath දාලා. එක පාරක් ඇති!",
      AhannaError: "ahanna() ඇහුවට උත්තරයක් කියවගන්න බැරි වුණා. ඉන්පුට් දීලා නැද්ද? නැත්නම් එක පේළියක් 1 MiB ඉක්මවලාද?"
    },
    comparison: {
      title: "Buriyani හයි ලෙවල්ද? ඔව්, හැදුවෙම එහෙමයි!",
      intro: "හයි ලෙවල් භාෂාවකින් කෝඩ් ලියද්දී මැෂින් එක ඇතුළේ වෙන හැම දේම ඔයාට බලාගන්න ඕනෙ නෑ. ඔන්න කුස්සි දෙකටම එකම වැඩේ. ඔක්කොම පිඟන් කීයද කියලා ගණන් කරලා ප්‍රින්ට් කරන්න!",
      buriyaniLines: "පේළි 6යි",
      cppLines: "පේළි 12යි",
      memory: "මෙමරි ගැන වද වෙන්න එපා",
      memoryInfo: "පොයින්ටර්ස්, malloc, free ඕනෙ නෑ. පිඟන් හෝදන වැඩේ Go වල garbage collector බලාගන්නවා.",
      types: "ටයිප් එක මාරු කරන්න පුළුවන්",
      typesInfo: "මුලින් {declaration} කියලා ලියලා පස්සේ {assignment} කිව්වත් අවුලක් නෑ.",
      structures: "පිඟන් එහෙම ගේන්න ඕනෙ නෑ",
      structuresInfo: "ලිස්ට්, මැප්, ස්ට්‍රිං ඔක්කොම මුල ඉඳන්ම තියෙනවා.",
      recipes: "රෙසිපියකට තවත් රෙසිපියක් දෙමු",
      recipesInfo: "රෙසිපියකට තමන් හදපු තැන තිබුණු වේරියබල් මතකයි (closures). තමන්වම ආයෙ රන් කරන්නත් පුළුවන් (recursion).",
      compile: "වෙනම කම්පයිල් කරන්න ඕනෙ නෑ",
      compileInfo: "ඉන්ටර්ප්‍රිටර් එක ඔයාගේ කෝඩ් එකෙන් හදපු syntax tree එක දිගේ ගිහින් කෝඩ් එක කෙළින්ම රන් කරනවා.",
      platforms: "ඕන තැනක උයමු",
      platformsInfo: "ටර්මිනල් එකේ CLI එකෙන් හරි බ්‍රවුසරෙන් හරි රන් වෙන්නේ එකම Go කෝඩ් එක.",
      summary: "මෙතැන C++ කෝඩ් එක ටිකක් දිගයි. ඒත් දත්ත වර්ග, මෙමරි පාවිච්චිය, වේගය වගේ දේවල් හුඟක් සියුම්ව පාලනය කරන්න C++ වලින් පුළුවන්. ගේම් එන්ජින්වලටයි කොටස් ගනුදෙනු පද්ධතිවලටයි C++ තෝරගන්නෙත් ඒකයි. හයි ලෙවල්, ලෝ ලෙවල් කියන්නේ භාෂාවේ ලෙවල් එක. කෝකියාගේ ලෙවල් එක නෙවෙයි!"
    },
    layers: {
      title: "Buriyani වැඩ කරන හැටි තට්ටුවෙන් තට්ටුව බලමු",
      intro: "හොඳ දම් බුරියානියක් වගේමයි. උඩින්ම ඔයා ලියන කෝඩ් එක. යටින්ම CPU එකට තේරෙන උපදෙස්.",
      source: "ඔයාගේ .bry කෝඩ් එක",
      highest: "උඩින්ම",
      interpreter: "Buriyani ඉන්ටර්ප්‍රිටර් එක",
      interpreterInfo: "lexer එක කෝඩ් එක කෑලිවලට වෙන් කරනවා. parser එක ඒවයින් syntax tree එක හදනවා. evaluator එක ඒක දිගේ ගිහින් කෝඩ් එක රන් කරනවා. තුනම ලියලා තියෙන්නේ Go වලින්.",
      wasmInfo: "{flags} දාලා කම්පයිල් කරපු කෝඩ් එක",
      bytecode: "බයිට්කෝඩ්",
      browser: "බ්‍රවුසරේ එන්ජිම",
      browserInfo: "උදාහරණයක් විදිහට Chrome වල තියෙන V8 එන්ජිම ලියලා තියෙන්නේ C++ වලින්.",
      machine: "මැෂින් කෝඩ්",
      machineInfo: "CPU එක ඇත්තටම ක්‍රියාත්මක කරන උපදෙස්",
      lowest: "යටින්ම",
      quote: "හැම හයි ලෙවල් භාෂාවක් යටම ලෝ ලෙවල් තට්ටු තියෙනවා. ඒ තට්ටු තමයි මුළු හට්ටියම දරාගෙන ඉන්නේ."
    },
    benchmarks: {
      title: "බෙන්ච්මාර්ක්ස් (හරිම විද්‍යාත්මකයි!)",
      intro: "අපි මැන්නේ වැදගත්ම දේවල් ටික.",
      note: "මේ ගණන් විහිළුවට හදපුවා. ඇත්තටම මැනලා නෑ. වේගෙ ඕනෙ නම් C++. දවල්ට කන්න නම් බුරියානි!",
      speed: "කොච්චර වේගවත්ද?",
      speedCpp: "පට්ට වේගෙන්",
      speedBry: "දවල් කෑම වෙද්දී",
      speedCaption: "C++ දිනුම්. අපි අහලකවත් නෑ. තොප්පිය ගලවලා ආචාර කරනවා!",
      aroma: "සුවඳ කොහොමද?",
      aromaCpp: "සුවඳක් නෑ",
      aromaBry: "හොඳටම සුවඳයි",
      aromaCaption: "එහා මේසෙට ගිහින් තමයි මැන්නේ.",
      lines: "Hello World ලියන්න පේළි කීයද?",
      linesCpp: "පේළි 5යි",
      linesBry: "පේළි 3යි",
      linesCaption: "කොට වුණා කියලා වඩා හොඳයි කියන්න බෑ. කොටයි කියලා නම් කියන්න පුළුවන්.",
      paper: "කඩදාසියක රන් වෙනවද?",
      paperCpp: "නෑ",
      paperBry: "නෑ",
      paperCaption: "දෙන්නම සමයි! කෝඩ් රන් කරන්න කම්පියුටරයක් ඕනෙ කියන එකට හැම භාෂාවම එකඟයි."
    },
    faq: {
      title: "කවුන්ටරේදී නිතර අහන ප්‍රශ්න",
      realQuestion: "Buriyani ඇත්තටම ප්‍රෝග්‍රැමිං ලැන්ග්වේජ් එකක්ද?",
      realAnswer: "ඔව් කියන්නත් පුළුවන්, නෑ කියන්නත් පුළුවන්. ලෙක්සර් එකයි පාර්සර් එකයි ඉන්ටර්ප්‍රිටර් එකයි තුනම ඇත්ත. ලියලා තියෙන්නේ Go වලින්. විහිළුව තියෙන්නේ කීවර්ඩ්වල!",
      beginnerQuestion: "කෝඩ් ලියන්න පටන් ගන්න අයට Buriyani හොඳයිද?",
      beginnerAnswer: "පළවෙනි දවසේ ඉතින් හැම ලැන්ග්වේජ් එකක්ම එන්ට්‍රි ලෙවල් තමයි. ලෙවල් එක තීරණය වෙන්නේ ඔයා ඒකෙන් හදන දේ අනුවයි.",
      paperQuestion: "කඩදාසියක Buriyani ලියන්න පුළුවන්ද?",
      paperAnswer: "ලියන්න පුළුවන්! හැබැයි රන් කරන්න නම් අනිත් ලැන්ග්වේජ් වගේම මේකටත් කම්පියුටරයක් ඕනෙ.",
      ahannaQuestion: "මෙතැන ahanna() අහන ප්‍රශ්නවලට උත්තර දෙන්නේ කොහොමද?",
      ahannaAnswer: "‘කන්න ▶’ ඔබන්න කලින් ‘ahanna() එකට ඉන්පුට්’ කියන කොටුවේ උත්තර ටික ලියන්න. පේළියකට එක ගානේ. රිසල්ට් එකේ හැම ප්‍රශ්නෙකටම පස්සේ ඒකට දුන්නු උත්තරේ පේනවා. ටර්මිනල් එකේදී නම් ahanna() අහන වෙලාවටම උත්තර දෙන්නත් පුළුවන්, පයිප් එකකින් උත්තර එවන්නත් පුළුවන්. උත්තර ඉවර වුණාම ලැබෙන්නේ his_pingana.",
      flavoursQuestion: "චිකන් ද, මටන් ද?",
      flavoursAnswer: "දෙකම හරි! බිත්තර දැම්මත් කම්පයිල් වෙනවා. වෙජිටබල් බුරියානිත් v0.4 මෙනුවට දාන්න හිතාගෙන ඉන්නේ.",
      productionQuestion: "ප්‍රොඩක්ෂන් එකට ලෑස්තිද?",
      productionAnswer: "ප්‍රොඩක්ෂන් එක දවල් කෑම නම් ඔව්!",
      internsQuestion: "ඉන්ටර්න්ලාට Buriyani කෝඩ් එක කෙළින්ම ප්‍රොඩක්ෂන් දාන්න පුළුවන්ද?",
      internsAnswer: "බෑ! කුස්සියෙන් එළියට යන්න කලින් හැම හට්ටියකම රස සීනියර් ෂෙෆ් කෙනෙක් බලනවා. කෝඩ් එකත් එහෙමයි. ඉන්ටර්න්ලා ලියනවා, සීනියර් ඉංජිනියර්ලා රිවීව් කරනවා. ඊට පස්සේ තමයි ප්‍රොඩක්ෂන් දාන්නේ. කවුරුත් රිවීව් නොකරපු කෝඩ් එකක් ප්‍රොඩක්ෂන් එකේදී අඩිය ඇල්ලුවොත් වැරැද්ද තියෙන්නේ වැඩේ කරපු පිළිවෙළේ. ඉන්ටර්න්ගේ නෙවෙයි.",
      goQuestion: "Go තෝරගත්තේ ඇයි?",
      goAnswer: "ඉක්මනට බිල්ඩ් වෙනවා, garbage collector එකකුත් තියෙනවා. WebAssembly වලට කම්පයිල් කරන්න පුළුවන් නිසා මුළු වැඩේම බ්‍රවුසරේ රන් වෙනවා. අනික ඉතින් කෝකියත් Go වලට කැමතියි!"
    },
    roadmap: {
      title: "ඊළඟට උයන්නේ මොනවද?",
      now: "දැන්",
      chicken: "වේරියබල්, රෙසිපි, පිඟන්, මෙනු, එරර්ස්.",
      next: "ඊළඟට",
      mutton: "මොඩියුල්ස්. මටන් ඉතින් තැම්බෙන්න ටිකක් වෙලා යනවානේ!",
      later: "ඊට පස්සේ",
      lamprais: "කෙසෙල් කොළේ ඔතපු async.",
      someday: "කවදා හරි",
      kottu: "වැඩ කීපයක් එකවර කරමු (concurrency). කොත්තුව පේන්න කලින් සද්දෙ ඇහෙයි!"
    },
    install: {
      title: "ටර්මිනල් එකෙත් උයමු",
      intro: "මේ ඉන්ටර්ප්‍රිටර් එකම CLI එකක් විදිහටත් තියෙනවා. ඔයාගේ කෝඩ් එක .bry ෆයිල් එකක් විදිහට සේව් කරලා රන් කරන්න.",
      requirements: "Go 1.22 හරි ඊට වඩා අලුත් වර්ෂන් එකක් හරි ඕනෙ. සෝස් කෝඩ් එක, issues සහ pull requests ඔක්කොම මෙතැනින් බලන්න පුළුවන්. {repository}"
    },
    contribute: {
      title: "එන්න, අපිත් එක්ක උයමු!",
      intro: "Buriyani ඕපන් සෝස්. කුස්සියේ දොරත් ඇරලා! අලුත් කීවර්ඩ් එකක්, රෙසිපියක්, එරර් එකක් තවත් පැහැදිලිව කියන හැටියක් හරි එඩිටර් එකට අලුත් වැඩක් හරි හිතේ තියෙනවද? අදහස් වගේම pull requests එවන්නත් පුළුවන්.",
      feature: "මෙනුවට අලුත් දෙයක්?",
      featureInfo: "අලුත් කීවර්ඩ් එකක් හරි රෙසිපියක් හරි මතක් වුණාද? GitHub එකේ issue එකක් දාලා අපිටත් කියන්න.",
      openIssue: "අදහස කියන්න →",
      code: "කෝඩ් එකට අත දෙමු",
      codeInfo: "රෙපෝ එක fork කරලා {command} රන් කරන්න. ඊට පස්සේ pull request එකක් එවන්න. මේ ඔයාගේ පළවෙනි එක වුණත් කමක් නෑ!",
      guide: "කරන හැටි බලන්න →",
      bug: "හට්ටිය අඩිය ඇල්ලුවද?",
      bugInfo: "බග් එකක් හම්බවුණාද? එරර් එක කියවලා තවත් පැටලුණාද? ඒ වෙලාවේ රන් කරපු කෝඩ් එක අපිට එවන්න.",
      report: "බග් එක ගැන කියන්න →"
    },
    footer: {
      summary: "Buriyani ඉන්ටර්ප්‍රිටර් එක ලියලා තියෙන්නේ Go වලින්. කම්පයිල් කරන්නේ WebAssembly වලට. රන් කරන්නේ C++ වලින් ලියපු බ්‍රවුසර් එන්ජිමක්.",
      credit: "මේක {author} විහිළුවට හදපු ප්‍රෝග්‍රැමිං ලැන්ග්වේජ් එකක්. කිසිම කෑම කඩයක් එක්ක අපේ සම්බන්ධයක් නෑ. කම්පයිල් කරද්දී කිසිම කුකුළෙකුට හානියක් වුණේ නෑ. දැනට තියෙන්නේ v0.1 “Chicken Dum” කෙටුම්පත."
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

// Keep the active message and its value on the element. Changing languages
// can then update the label without repeating the action that produced it.
function setMessage(el, key, value) {
  el.dataset.i18n = key;
  if (value == null) delete el.dataset.i18nValue;
  else el.dataset.i18nValue = value;
  translateElement(el);
}

function translateElement(el) {
  const { lang, message } = resolveTranslation(el.dataset.i18n);
  if (typeof message !== "string") return;
  el.lang = lang;
  if (!el.childElementCount) {
    el.textContent = message.replace("{value}", () => el.dataset.i18nValue ?? "");
    return;
  }

  // Reuse the original nodes so translators can reorder links and inline code
  // without supplying HTML. Leave the sentence intact if a slot is missing.
  const slots = new Map(Array.from(el.children, child => [`{${child.dataset.i18nSlot}}`, child]));
  const parts = message.split(/(\{\w+\})/g);
  if ([...slots.keys()].every(slot => parts.includes(slot))) {
    el.replaceChildren(...parts.map(part => slots.get(part) ?? part));
  }
}

function applyTranslations(lang) {
  document.documentElement.lang = Object.hasOwn(T, lang) ? lang : "en";

  document.querySelectorAll("[data-i18n]").forEach(translateElement);

  // Stacked rows use the same translated headings as the desktop table.
  const headers = document.querySelectorAll("#menu thead th");
  for (const cell of document.querySelectorAll("#kw td")) {
    cell.dataset.l = headers[cell.cellIndex].textContent;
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
// Only advertise localization once the translation script has finished setup.
window.buriyaniI18n = {
  setMessage,
  tipKeys: Object.keys(T.en.tips),
  loadingKeys: Object.keys(T.en.loading)
};
languagePicker.hidden = false;
