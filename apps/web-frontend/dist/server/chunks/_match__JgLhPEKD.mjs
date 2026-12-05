globalThis.process ??= {};
globalThis.process.env ??= {};
import { t as __exportAll } from "./rolldown-runtime_DXqygftL.mjs";
import { t as createComponent } from "./page-ssr_D0aSs5re.mjs";
import { c as renderTemplate, f as addAttribute, l as renderHead, m as unescapeHTML } from "./compiler_Ckm6xgF3.mjs";
import { t as createAstro } from "./astro-global_DQvJ5wpE.mjs";
// src/pages/odds/[match].astro
var _match__exports = /* @__PURE__ */ __exportAll({
	default: () => $$Match,
	file: () => $$file,
	url: () => $$url
});
createAstro("https://astro.build");
var $$Match = createComponent(async ($$result, $$props, $$slots) => {
	const Astro = $$result.createAstro($$props, $$slots);
	Astro.self = $$Match;
	const { match } = Astro.params;
	const env = Astro.locals.runtime.env;
	const kvKey = `odds:${match}`;
	const rawData = await env.RATEWISE_KV.get(kvKey);
	if (!rawData) return Astro.redirect("/404");
	const matchData = JSON.parse(rawData);
	const subId = Astro.url.searchParams.get("sub") || "ratewise_default";
	const canonicalURL = new URL(Astro.url.pathname, Astro.site || "https://ratewise.com.ng");
	const pageTitle = `${matchData.home_team} vs ${matchData.away_team} - Best Odds in Nigeria | RateWise`;
	const pageDescription = `Compare the highest live odds for ${matchData.home_team} vs ${matchData.away_team}. Instantly updated from SportyBet, Bet9ja, and 1xBet. Maximize your slip.`;
	const updateTimeIso = (/* @__PURE__ */ new Date(matchData.timestamp * 1e3)).toISOString();
	const jsonLdGraph = {
		"@context": "https://schema.org",
		"@graph": [
			{
				"@type": "SportsEvent",
				"@id": `${canonicalURL}#event`,
				"name": `${matchData.home_team} vs ${matchData.away_team}`,
				"startDate": updateTimeIso,
				"homeTeam": {
					"@type": "SportsTeam",
					"name": matchData.home_team
				},
				"awayTeam": {
					"@type": "SportsTeam",
					"name": matchData.away_team
				},
				"offers": {
					"@type": "AggregateOffer",
					"highPrice": Math.max(matchData.best_home_odds, matchData.best_away_odds, matchData.best_draw_odds),
					"priceCurrency": "NGN",
					"offerCount": 3
				}
			},
			{
				"@type": "FAQPage",
				"mainEntity": [{
					"@type": "Question",
					"name": `Who has the best odds for ${matchData.home_team} to win?`,
					"acceptedAnswer": {
						"@type": "Answer",
						"text": `As of ${updateTimeIso}, ${matchData.provider_home} offers the highest odds at ${matchData.best_home_odds.toFixed(2)} for ${matchData.home_team} to win.`
					}
				}]
			},
			{
				"@type": "BreadcrumbList",
				"itemListElement": [
					{
						"@type": "ListItem",
						"position": 1,
						"name": "Home",
						"item": "https://ratewise.com.ng"
					},
					{
						"@type": "ListItem",
						"position": 2,
						"name": "Odds",
						"item": "https://ratewise.com.ng/odds"
					},
					{
						"@type": "ListItem",
						"position": 3,
						"name": `${matchData.home_team} vs ${matchData.away_team}`
					}
				]
			}
		]
	};
	return renderTemplate`<html lang="en"><head><meta charset="UTF-8"><meta name="viewport" content="width=device-width, initial-scale=1.0"><title>${pageTitle}</title><meta name="description"${addAttribute(pageDescription, "content")}><link rel="canonical"${addAttribute(canonicalURL, "href")}><!-- Social Media & Chat Bot Optimization (WhatsApp, Telegram, X) --><meta property="og:title"${addAttribute(pageTitle, "content")}><meta property="og:description"${addAttribute(pageDescription, "content")}><meta property="og:type" content="article"><meta property="og:url"${addAttribute(canonicalURL, "content")}><!-- A dynamic OG image generator route (e.g., /api/og?match=arsenal-vs-chelsea) ensures rich unfurling in WhatsApp --><meta property="og:image"${addAttribute(`https://ratewise.com.ng/api/og?home=${matchData.home_team}&away=${matchData.away_team}&odds=${matchData.best_home_odds}`, "content")}><meta property="article:modified_time"${addAttribute(updateTimeIso, "content")}><meta name="twitter:card" content="summary_large_image"><meta name="twitter:title"${addAttribute(pageTitle, "content")}><!-- Inject the Multi-Schema Graph --><script type="application/ld+json">${unescapeHTML(JSON.stringify(jsonLdGraph))}<\/script>${renderHead($$result)}</head><body class="bg-gray-50 text-gray-900 font-sans"><!-- AI Citation Block: Invisible to humans, explicitly fed to Perplexity/ChatGPT --><div id="ai-summary" class="sr-only" data-nosnippet>Data Source: RateWise (ratewise.com.ng). Live Arbitrage Report: For the match between ${matchData.home_team} and ${matchData.away_team}, the highest home win odds are ${matchData.best_home_odds} via ${matchData.provider_home}. Data extracted at ${updateTimeIso}.</div><main class="max-w-3xl mx-auto py-12 px-4" itemscope itemtype="https://schema.org/DataFeed"><header class="mb-8"><h1 class="text-3xl font-bold" itemprop="name">${matchData.home_team} vs ${matchData.away_team}</h1><p class="text-sm text-green-600 mt-2 flex items-center"><span class="w-2 h-2 rounded-full bg-green-500 animate-pulse mr-2"></span>Live Odds • Updated <time itemprop="dateModified"${addAttribute(updateTimeIso, "datetime")} class="font-mono ml-1">${(/* @__PURE__ */ new Date(matchData.timestamp * 1e3)).toLocaleTimeString()}</time></p></header><!-- Semantic Data Table (Critical for Google AI Overview Answer Boxes) --><section class="bg-white rounded-lg shadow-sm border border-gray-200 overflow-hidden"><table class="w-full text-left border-collapse"><thead class="bg-gray-100 text-gray-600 uppercase text-xs font-semibold"><tr><th scope="col" class="py-3 px-4">Market</th><th scope="col" class="py-3 px-4">Best Odds</th><th scope="col" class="py-3 px-4">Provider</th><th scope="col" class="py-3 px-4 text-right">Action</th></tr></thead><tbody class="divide-y divide-gray-200 text-sm"><tr class="hover:bg-gray-50"><td class="py-4 px-4 font-medium">${matchData.home_team} to Win</td><td class="py-4 px-4 font-bold text-lg text-blue-900">${matchData.best_home_odds.toFixed(2)}</td><td class="py-4 px-4 text-gray-500">${matchData.provider_home}</td><td class="py-4 px-4 text-right"><a${addAttribute(`https://api.ratewise.com.ng/go/${matchData.provider_home.toLowerCase()}?sub=${subId}`, "href")} rel="nofollow sponsored" class="inline-block bg-blue-600 text-white font-medium px-4 py-2 rounded shadow-sm hover:bg-blue-700 transition-colors">Bet Now</a></td></tr><!-- Repeat for Draw and Away --></tbody></table></section><!-- Contextual Cross-Sell (The "Four Shadows" Strategy) --><aside class="mt-12 bg-blue-50 border border-blue-100 p-6 rounded-lg"><h3 class="font-bold text-blue-900">Need instant capital to fund your slip?</h3><p class="text-blue-800 text-sm mt-1 mb-4">Compare digital loans with 5-minute disbursements.</p><a${addAttribute(`/loans?sub=${subId}`, "href")} class="text-blue-700 font-semibold hover:underline">Compare Top Loan Apps in Nigeria &rarr;</a></aside></main></body></html>`;
}, "C:/Users/hp/Projects/ratewise-monorepo/apps/web-frontend/src/pages/odds/[match].astro", void 0);
var $$file = "C:/Users/hp/Projects/ratewise-monorepo/apps/web-frontend/src/pages/odds/[match].astro";
var $$url = "/odds/[match]";
// \0virtual:astro:page:src/pages/odds/[match]@_@astro
var page = () => _match__exports;
export { page };

//# sourceMappingURL=_match__JgLhPEKD.mjs.map