package match

import (
	"regexp"
	"strings"
)

// Skills of work outside software: what postings in marketing, finance, sales, design, care,
// trades and offices name, and a CV can show. One line for one skill, its spellings divided
// by "=". Kept apart from the technologies, because the check for invented facts in a CV reads
// those by their exact names.
var trades = map[string]string{}

const tradeList = `
seo=search engine optimization=search engine optimisation|sem=search engine marketing=paid search|google ads=adwords|meta ads=facebook ads=instagram ads
google analytics=ga4|social media=social media marketing=social media management=social media manager|content writing=copywriting=content creation=copywriter=content writer=blog writing
content marketing=content strategy|email marketing=mailchimp=newsletters|influencer marketing=influencer campaigns|digital marketing=online marketing=performance marketing
brand management=branding=brand strategy|market research=consumer research=primary research|campaign management=marketing campaigns=ad campaigns|event management=event planning=event coordination=organising events=organizing events
public relations=media relations=press releases|community management|affiliate marketing|marketing automation=hubspot=marketo|canva|photoshop=adobe photoshop|illustrator=adobe illustrator|indesign|premiere pro=video editing=final cut=capcut
after effects=motion graphics|graphic design=graphic designer|photography|ui design=ux design=ui/ux=user interface design|user research=usability testing|wordpress=webflow|shopify=woocommerce|e-commerce=ecommerce
microsoft excel=ms excel=ms-excel=advanced excel=spreadsheets=google sheets|powerpoint=google slides=ms powerpoint|microsoft office=ms office=ms-office=microsoft 365=office 365|google workspace|data entry
accounting=accountancy=accounting principles|bookkeeping=book keeping|tally=tally erp=tallyprime=tally prime|quickbooks=xero=zoho books|sap=sap fico=sap s/4hana|gst=gst returns=gst filing|taxation=income tax=tax returns=tds=tax filing=vat returns
accounts payable|accounts receivable|bank reconciliation=reconciliations=reconciliation|invoicing=billing|payroll=payroll processing|auditing=internal audit=statutory audit=external audit=audits|financial analysis=financial analyst=financial statements
financial modelling=financial modeling|valuation=dcf|budgeting=budgets|forecasting=forecasts|financial reporting=management reporting=mis reports=mis reporting|ifrs=gaap=us gaap=ind as|cost accounting=costing|risk management=risk assessment|equity research|investment banking|treasury|credit analysis=credit risk|kyc=aml=anti-money laundering
sales=sales experience=inside sales=field sales=b2b sales=retail sales|business development|lead generation=prospecting|cold calling=outbound calls|negotiation=negotiating|account management=key accounts=key account management|salesforce=crm=zoho crm|customer service=customer support=client service=customer care=client servicing|telesales=telemarketing|customer success
merchandising=visual merchandising|inventory management=stock management=inventory control=stock control|cash handling=point of sale=pos systems|supply chain=supply chain management|logistics|procurement=purchasing=sourcing|warehouse=warehousing|import export=exim=customs clearance|vendor management=supplier management|demand planning
recruitment=recruiting=talent acquisition|onboarding|employee relations=industrial relations|performance management|training and development=learning and development|hris=workday=bamboohr|labour law=labor law=employment law
project management=project manager=pmp=prince2|scrum=agile|business analysis=business analyst=requirements gathering|process improvement=lean=six sigma=lean six sigma|quality assurance=quality control=iso 9001|operations management|change management|stakeholder management
data analysis=data analytics=data analyst=data analysts=analysing data=analyzing data|statistics=statistical analysis|spss=stata|survey design=surveys|report writing=report preparation|research=academic research|a/b testing=conversion optimisation=conversion optimization
legal research=legal drafting|contract management=contract drafting=contract review|compliance=regulatory compliance|company secretarial=corporate law|intellectual property
patient care=direct patient care|medication administration|phlebotomy=venepuncture|first aid=cpr=bls=acls|wound care|care planning=care plans|electronic health records=ehr=emr|infection control|triage|clinical trials=clinical research|good clinical practice=ich-gcp=ich gcp=ich-gcp guidelines=gcp guidelines|icu=intensive care=critical care|physiotherapy|pharmacology|nutrition=dietetics|mental health=counselling=counseling
teaching=classroom teaching=tutoring|lesson planning=lesson plans=curriculum development=curriculum design|classroom management|special education=special needs|e-learning=instructional design|safeguarding=child protection|childcare=early years
autocad=auto cad|solidworks=solid works|revit=bim|catia=creo|sketchup=sketch up|ansys=finite element|plc=plc programming|hvac|electrical installation=electrical wiring|welding|machining=cnc|preventive maintenance=equipment maintenance|quantity surveying=bill of quantities|site supervision=construction management|civil engineering=structural design|surveying|gis=arcgis=qgis
food safety=haccp=food hygiene|food preparation=cooking=culinary|barista|housekeeping|front desk=reception=front office|reservations=opera pms|bartending|catering=banquets
translation=translating|interpreting=interpretation|proofreading=copy editing=copyediting|editing|journalism=reporting news|transcription|technical writing|scheduling=calendar management=diary management|administrative support=office administration=clerical|minutes=minute taking|travel arrangements=travel booking
laboratory=lab techniques=wet lab|pcr=qpcr|hplc=chromatography|cell culture|microbiology|gmp=glp|driving licence=driver's license=driving license=driver's licence=drivers license|forklift|security clearance|cctv|agronomy=crop management
`

// longest is the most words one spelling has.
var longest = 1

func init() {
	for _, line := range strings.FieldsFunc(tradeList, func(r rune) bool { return r == '\n' || r == '|' }) {
		names := strings.Split(line, "=")
		for _, n := range names {
			trades[n] = names[0]
			longest = max(longest, strings.Count(n, " ")+1)
		}
	}
}

// Trades finds the skills of work outside software that a text names.
func Trades(text string) map[string]bool {
	out := map[string]bool{}
	text = strings.NewReplacer("’", "'", " & ", " and ").Replace(strings.ToLower(text))
	for _, part := range strings.FieldsFunc(text, func(r rune) bool { // a name never runs across a comma or a line
		return strings.ContainsRune(",;:()[]{}|•·*\n\t!?\"“”", r)
	}) {
		ws := strings.Fields(part)
		for i, w := range ws {
			ws[i] = strings.Trim(w, ".-_/'")
		}
		for i := 0; i < len(ws); i++ {
			for n := min(longest, len(ws)-i); n > 0; n-- {
				name, ok := trades[strings.Join(ws[i:i+n], " ")]
				if !ok && n == 1 && strings.Contains(ws[i], "/") { // "SEO/SEM"
					for _, x := range strings.Split(ws[i], "/") {
						if t, ok := trades[x]; ok {
							out[t] = true
						}
					}
				}
				if ok {
					out[name] = true
					i += n - 1
					break
				}
			}
		}
	}
	return out
}

var (
	clinic   = regexp.MustCompile(`(?i)\bclinical (?:trials?|research|data|stud(?:y|ies)|operations|monitor\w*)\b|\bICH\b|good clinical practice`)
	clouds   = regexp.MustCompile(`(?i)google cloud|\baws\b|\bazure\b|kubernetes|bigquery|terraform`)
	practice = regexp.MustCompile(`\bGCP\b`)
)

// InClinic tells whether a text is about clinical research, where GCP is good clinical
// practice and not Google Cloud.
func InClinic(text string) bool { return clinic.MatchString(text) && !clouds.MatchString(text) }

// Skills are all skills a text names, in software and outside it.
func Skills(text string) map[string]bool {
	out := Trades(text)
	if InClinic(text) {
		if practice.MatchString(text) {
			out["good clinical practice"] = true
		}
		delete(out, "recruitment") // of patients
		delete(out, "onboarding")  // of hospitals
	}
	if out["clinical trials"] {
		out["research"] = true
	}
	for t := range Terms(text) {
		if t == "excel" {
			t = "microsoft excel"
		}
		out[t] = true
	}
	return out
}
