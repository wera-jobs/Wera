package filter

// Location matching uses curated pattern lists, all case-insensitive
// except the state codes (see usState). A location is read place by place
// ("London; New York" is two): one place in the US keeps the job, else a
// non-US marker drops it; anything else (e.g. plain "Remote") is ambiguous
// and kept, and the LLM pass confirms later.

var usPositivePatterns = []string{
	// Country-level
	`united states`, `\busa\b`, `u\.s\.a`, `u\.s\.`,
	`us remote`, `remote[-– ]us\b`, `remote:\s*us\b`, `us[- ]only`,
	`anywhere in the us`, `across the us`, `(?-i:\bUS\b)`,
	// US states
	`alabama`, `alaska`, `arizona`, `arkansas`, `california`, `colorado`,
	`connecticut`, `delaware`, `florida`, `georgia`, `hawaii`, `idaho`,
	`illinois`, `indiana`, `iowa`, `kansas`, `kentucky`, `louisiana`,
	`maine`, `maryland`, `massachusetts`, `michigan`, `minnesota`,
	`mississippi`, `missouri`, `montana`, `nebraska`, `nevada`,
	`new hampshire`, `new jersey`, `new mexico`, `new york`,
	`north carolina`, `north dakota`, `ohio`, `oklahoma`, `oregon`,
	`pennsylvania`, `rhode island`, `south carolina`, `south dakota`,
	`tennessee`, `texas`, `utah`, `vermont`, `virginia`, `washington`,
	`west virginia`, `wisconsin`, `wyoming`, `washington,? d\.?c`,
	// Major US cities / areas
	`new york city`, `san francisco`, `los angeles`, `seattle`, `chicago`,
	`boston`, `austin`, `dallas`, `houston`, `denver`, `atlanta`,
	`phoenix`, `miami`, `philadelphia`, `san diego`, `raleigh`,
	`charlotte`, `nashville`, `minneapolis`, `detroit`, `portland`,
	`salt lake city`, `las vegas`, `pittsburgh`, `indianapolis`,
	`kansas city`, `st\.? louis`, `saint louis`, `milwaukee`,
	`baltimore`, `arlington`, `mclean`, `silicon valley`, `new england`, `bay area`,
	`palo alto`, `mountain view`, `sunnyvale`, `santa clara`,
	`san mateo`, `redwood city`, `cupertino`, `alameda`,
}

// notStates are places abroad named like a US state.
const notStates = `(?i)\bbaja california( sur)?\b`

// stateCodes are the US states' codes.
const stateCodes = `AL|AK|AZ|AR|CA|CO|CT|DE|FL|GA|HI|ID|IL|IN|IA|KS|KY|LA|ME|MD|MA|MI|MN|MS|MO|` +
	`MT|NE|NV|NH|NJ|NM|NY|NC|ND|OH|OK|OR|PA|RI|SC|SD|TN|TX|UT|VT|VA|WA|WV|WI|WY|DC`

// usState matches a state code: in capitals anywhere ("Austin TX",
// "US-TX-Austin"), or in any case where only a code stands, after a comma
// ("austin, tx"). "de", "in", "or" and "me" are words (#435).
const usState = `\b(?:` + stateCodes + `)\b|(?i),\s*(?:` + stateCodes + `)\s*(?:$|[,(|]|\d{5})`

// codeAbroad pairs codes that are also a country's or region's with the
// places they stand for there: "Berlin, DE" is Germany, "Toronto, ON, CA"
// Canada, while "Vancouver, WA" and "Dublin, OH" are in the US.
var codeAbroad = map[string]string{
	"DE": `germany|deutschland|berlin|munich|m[uü]nchen|hamburg|frankfurt|cologne|k[oö]ln|stuttgart|d[uü]sseldorf|leipzig|dresden|nuremberg|n[uü]rnberg|bonn|hannover|karlsruhe`,
	"IN": `india\b|bangalore|bengaluru|chennai|hyderabad|pune|mumbai|delhi|gurgaon|gurugram|noida|kolkata|ahmedabad|jaipur|kochi|coimbatore|karnataka|telangana|maharashtra|tamil nadu|haryana`,
	"CA": `canada|toronto|vancouver|montr[eé]al|ottawa|calgary|edmonton|winnipeg|qu[eé]bec|waterloo|kitchener|mississauga|halifax|british columbia|alberta|manitoba|saskatchewan|nova scotia|new brunswick|newfoundland|,\s*ontario|,\s*(?:ON|BC|QC|AB|MB|SK|NS|NB)\b`,
	"IL": `israel|tel[ -]aviv|jerusalem|haifa|herzliya|petah tikva|ramat gan|netanya|be'?er sheva|yokneam`,
	"CO": `colombia|bogot[aá]|medell[ií]n|cali|barranquilla`,
	"AR": `argentina|buenos aires|c[oó]rdoba|rosario`,
	"ID": `indonesia|jakarta|bandung|surabaya|bali`,
	"MA": `casablanca|rabat|marrakech`,
	"WA": `perth|western australia`,
	"PA": `panama city`,
}

// nonUSAreaPatterns are regions and countries abroad.
var nonUSAreaPatterns = []string{
	// Regions
	`emea`, `apac`, `latam`, `european union`, `\beurope\b`, `\beu\b`, `\buk\b`,
	// Countries
	`united kingdom`, `england`, `scotland`, `wales`, `northern ireland`,
	`ireland`, `france`, `germany`, `netherlands`, `belgium`, `spain`,
	`portugal`, `italy`, `switzerland`, `sweden`, `denmark`, `norway`,
	`finland`, `poland`, `austria`, `czech republic`, `czechia`, `slovakia`,
	`hungary`, `romania`, `bulgaria`, `greece`, `turkey`, `turkiye`,
	`ukraine`, `russia`, `belarus`, `lithuania`, `latvia`, `estonia`,
	`croatia`, `serbia`, `slovenia`, `bosnia`, `north macedonia`, `albania`,
	`montenegro`, `luxembourg`, `malta`, `cyprus`, `iceland`,
	`israel`, `united arab emirates`, `saudi arabia`, `qatar`, `kuwait`,
	`bahrain`, `egypt`, `morocco`, `kenya`, `nigeria`, `ghana`,
	`south africa`, `india`, `pakistan`, `bangladesh`, `sri lanka`, `nepal`,
	`singapore`, `malaysia`, `indonesia`, `philippines`, `vietnam`,
	`thailand`, `cambodia`, `japan`, `china`, `taiwan`, `south korea`,
	`korea`, `hong kong`, `macau`, `australia`, `new zealand`, `canada`,
	`mexico`, `brazil`, `argentina`, `chile`, `colombia`, `peru`,
	`costa rica`, `panama`, `guatemala`, `dominican republic`,
}

// nonUSPatterns are cities abroad; many share their name with a US town.
var nonUSPatterns = []string{
	`london`, `manchester`, `edinburgh`, `glasgow`, `dublin`, `cork`,
	`paris`, `lyon`, `berlin`, `munich`, `hamburg`, `frankfurt`,
	`amsterdam`, `rotterdam`, `brussels`, `madrid`, `barcelona`, `lisbon`,
	`milan`, `rome`, `zurich`, `geneva`, `stockholm`, `copenhagen`, `oslo`,
	`helsinki`, `warsaw`, `krakow`, `prague`, `budapest`, `bucharest`,
	`vienna`, `istanbul`, `ankara`, `tel aviv`, `jerusalem`, `haifa`,
	`dubai`, `abu dhabi`, `riyadh`, `doha`, `cairo`, `nairobi`, `lagos`,
	`accra`, `johannesburg`, `cape town`, `bangalore`, `bengaluru`,
	`chennai`, `hyderabad`, `pune`, `mumbai`, `new delhi`, `delhi`,
	`gurgaon`, `gurugram`, `noida`, `kolkata`, `karachi`, `lahore`,
	`colombo`, `kuala lumpur`, `jakarta`, `manila`, `hanoi`,
	`ho chi minh`, `bangkok`, `tokyo`, `osaka`, `kyoto`, `beijing`,
	`shanghai`, `shenzhen`, `hangzhou`, `taipei`, `seoul`, `sydney`,
	`melbourne`, `brisbane`, `perth`, `auckland`, `wellington`, `toronto`,
	`vancouver`, `montreal`, `ottawa`, `calgary`, `quebec`, `waterloo`,
	`mexico city`, `monterrey`, `guadalajara`, `sao paulo`,
	`rio de janeiro`, `buenos aires`, `santiago`, `bogota`, `lima`,
	`kyiv`, `moscow`, `minsk`, `vilnius`, `riga`, `tallinn`, `zagreb`,
	`belgrade`, `ljubljana`,
}
