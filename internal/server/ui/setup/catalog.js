"use strict";
/* Kinds of work: the list to choose from, search, and matching a chosen role to a posting title.
   Each line is "Name = other titles for the same work". A "?" marks a word people type but titles rarely use. */
const cat_TEXT = `
# Software
Software Engineer = software developer, software development engineer, sde, swe, sse, programmer, application developer, ?coder, ?software, ?it engineer, ?computer engineer
Full Stack Developer = full stack engineer, full stack, mern stack developer, mean stack developer, ?mern, ?mean
Frontend Developer = frontend engineer, frontend, ui developer, ui engineer
Backend Developer = backend engineer, backend, api developer, ?server side developer
Web Developer = web engineer, web application developer
Java Developer = java software engineer, spring boot developer, j2ee developer, ?core java
Python Developer = django developer, ?flask, ?fastapi
React Developer = react js developer, next js developer, ?reactjs
JavaScript Developer = typescript developer, ?js developer, ?js, ?ts developer
Node.js Developer = node developer, ?nodejs, ?express
.NET Developer = dotnet developer, c# developer, asp.net developer, ?csharp
Android Developer = android engineer, android app developer, ?kotlin developer
iOS Developer = ios engineer, swift developer, iphone developer
Mobile App Developer = mobile developer, mobile engineer, react native developer, app developer, mobile, ?app maker
Flutter Developer = dart developer, ?flutter
PHP Developer = laravel developer, magento developer, ?laravel
C++ Developer = cpp developer, c++ software engineer, ?c programmer
Go Developer = golang developer, golang engineer, ?golang
Salesforce Developer = salesforce engineer, apex developer, ?sfdc
WordPress Developer = shopify developer, webflow developer, ?wordpress
Game Developer = game programmer, unity developer, unreal developer, gameplay engineer, ?gamedev
Software Architect = application architect, technical architect, enterprise architect, platform architect

# Data and AI
Data Analyst = data analytics, reporting analyst, analytics associate, ?da, ?data analysis
Data Scientist = data science, decision scientist, ?ds
Data Engineer = data engineering, big data engineer, etl developer, databricks developer, snowflake developer, ?de
Machine Learning Engineer = ml engineer, ?ml, ?machine learning, ?mle
AI Engineer = artificial intelligence engineer, applied ai engineer, ai developer, ?ai, ?aie
Generative AI Engineer = genai engineer, llm engineer, agentic ai engineer, ?genai, ?llm, ?chatgpt
Business Intelligence Analyst = bi analyst, bi developer, power bi developer, tableau developer, ?bi, ?power bi, ?tableau
AI Research Scientist = ai researcher, machine learning scientist, applied scientist, research engineer machine learning, ai scientist, ?deep learning
MLOps Engineer = ml platform engineer, llmops engineer, ?mlops
Analytics Engineer = dbt developer, ?dbt
Computer Vision Engineer = image processing engineer, perception engineer, ?cv engineer, ?computer vision
NLP Engineer = natural language processing engineer, conversational ai engineer, ?nlp
AI Architect = generative ai architect, applied ai architect, machine learning architect
Data Architect = data modeler, data warehouse architect, ?data modeling
Quantitative Analyst = quant analyst, quantitative researcher, quant researcher, quant associate, ?quant
Statistician = biostatistician, statistical analyst, ?statistics
Prompt Engineer = ai trainer, prompt writer, ?prompting
Data Governance Analyst = data quality analyst, data steward, data governance manager, ?data governance
Product Analyst = growth analyst, ?product analytics

# Cloud and infrastructure
DevOps Engineer = devsecops engineer, build and release engineer, ?devops, ?cloud and devops, ?ci cd
Cloud Engineer = aws engineer, azure engineer, gcp engineer, cloud developer, cloud infrastructure engineer, ?aws, ?azure, ?gcp, ?cloud
Site Reliability Engineer = sre, reliability engineer software, production engineer software
System Administrator = systems administrator, linux administrator, windows administrator, server administrator, ?sysadmin, ?sys admin
Network Engineer = network administrator, network support engineer, network operations engineer, ?ccna, ?noc, ?networking
IT Support Engineer = it support specialist, it support technician, desktop support engineer, it technician, it support, it helpdesk, ?it, ?desktop support
Solutions Architect = solution architect, aws solutions architect, azure solutions architect, pre sales architect
Cloud Architect = aws architect, azure architect, cloud solutions architect, infrastructure architect
Platform Engineer = kubernetes engineer, infrastructure engineer, ?kubernetes, ?infra
Database Administrator = sql dba, oracle dba, database engineer, dba, ?sql
Help Desk Technician = help desk analyst, service desk analyst, service desk engineer, ?helpdesk
Systems Engineer = system engineer, distributed systems engineer
IT Manager = it operations manager, it infrastructure manager, it director, head of it
SAP Consultant = sap fico consultant, sap abap developer, sap mm consultant, sap basis consultant, sap analyst, ?sap, ?abap
ServiceNow Developer = servicenow administrator, servicenow consultant, ?servicenow
Storage and Backup Engineer = storage engineer, backup engineer, storage administrator
Data Center Technician = data centre technician, data center engineer, data center operations technician

# Security
Cybersecurity Analyst = security analyst, information security analyst, cyber security analyst, ?cyber security, ?cybersecurity, ?infosec
Security Engineer = cyber security engineer, information security engineer, security software engineer, ?security
SOC Analyst = security operations analyst, security operations center analyst, ?soc
Penetration Tester = ethical hacker, pentester, red team operator, red team engineer, offensive security engineer, ?pen tester, ?hacker, ?vapt
Application Security Engineer = product security engineer, appsec engineer, ?appsec
Network Security Engineer = firewall engineer, network security administrator
Cloud Security Engineer = cloud security architect, cloud security specialist
GRC Analyst = governance risk and compliance analyst, it risk analyst, it compliance analyst, security compliance analyst, ?grc, ?iso 27001
Identity and Access Management Engineer = iam engineer, iam analyst, identity engineer, ?iam
Threat Intelligence Analyst = threat analyst, threat hunter, ?threat hunting
Digital Forensics Analyst = incident responder, forensic analyst, incident response analyst, ?dfir
Security Architect = cyber security architect, information security architect
IT Auditor = information systems auditor, it audit associate, ?cisa
Data Privacy Analyst = privacy analyst, data protection officer, privacy manager, ?gdpr, ?dpo
Information Security Manager = cyber security manager, chief information security officer, security program manager, ciso

# Hardware and electronics
Embedded Software Engineer = embedded engineer, embedded systems engineer, embedded developer, automotive software engineer, ?embedded, ?embedded c
Electronics Engineer = electronic engineer, ece engineer, electronics design engineer, ?ece, ?electronics
Hardware Engineer = hardware design engineer, hardware developer, board design engineer
VLSI Design Engineer = rtl design engineer, asic design engineer, chip design engineer, ic design engineer, ?vlsi, ?chip design
Firmware Engineer = firmware developer, bsp engineer, device driver developer, ?firmware
Design Verification Engineer = verification engineer, soc verification engineer, validation engineer silicon, ?uvm
PCB Design Engineer = pcb designer, pcb layout engineer, ?pcb
FPGA Engineer = fpga design engineer, ?fpga
Robotics Engineer = robotics software engineer, robotics scientist, robotics developer, ?ros, ?robotics
IoT Engineer = iot developer, iot solutions engineer, ?iot
Physical Design Engineer = physical design lead, sta engineer
Analog Design Engineer = analog engineer, mixed signal design engineer
RF Engineer = radio frequency engineer, antenna engineer, wireless engineer, ?rf
Telecom Engineer = telecommunications engineer, telecom technician, 5g engineer, ?telecom
Semiconductor Process Engineer = wafer process engineer, fab process engineer
Test and Validation Engineer = hardware test engineer, validation engineer, hardware validation engineer
Power Electronics Engineer = inverter engineer, battery engineer, ?battery

# Design
Graphic Designer = visual designer, graphics designer, communication designer, ?photoshop
UI/UX Designer = ux designer, ui designer, ui ux designer, user experience designer, user interface designer, ?ux, ?ui, ?uiux, ?figma
Product Designer = digital product designer
Interior Designer = interior design consultant, interior decorator, ?interiors
Motion Graphics Designer = motion designer, motion graphics artist, ?after effects
Web Designer = website designer, digital designer
UX Researcher = user researcher, design researcher, ?user research
Fashion Designer = apparel designer, textile designer, garment designer
Industrial Designer = product design engineer, ?product design
3D Artist = 3d modeler, 3d designer, 3d generalist, blender artist, ?3d
Animator = 2d animator, 3d animator, character animator, ?animation
Illustrator = storyboard artist, concept artist, digital illustrator
Art Director = creative art director
Creative Director = head of creative, associate creative director
Game Designer = game level designer, game artist, ?games
Design Manager = head of design, design director, ux manager
Packaging Designer = packaging artwork designer
Jewellery Designer = jewelry designer
Service Designer = design strategist

# Product and project
Product Manager = technical product manager, associate product manager, product lead, ai product manager, ?pm, ?apm, ?product
Project Manager = technical project manager, it project manager, project lead, ?pm, ?pmp
Business Analyst = business systems analyst, systems analyst, it business analyst, functional analyst, ?ba
Product Owner = agile product owner, ?po
Program Manager = programme manager, technical program manager, ?tpm, ?pgm, ?pm
Scrum Master = agile coach, agile scrum master, ?agile
Project Coordinator = project administrator, project assistant, project support officer
Project Management Officer = pmo analyst, pmo lead, pmo manager, ?pmo
Engineering Manager = software engineering manager, software development manager, head of engineering, director of engineering, development manager, ?em
Technical Lead = tech lead, team lead software, lead developer, ?tl
Chief Technology Officer = cto, vp of engineering
Management Consultant = strategy consultant, business consultant, ?consulting, ?consultant
Technology Consultant = it consultant, technical consultant, digital transformation consultant, ai consultant, generative ai consultant
Strategy Manager = corporate strategy manager, strategy analyst, strategy associate, ?strategy
Forward Deployed Engineer = fde, forward deployed software engineer, forward deployed ai engineer, ?forward deployed
Founder's Office Associate = chief of staff, founders office, entrepreneur in residence
Head of Product = product director, director of product, vp of product, chief product officer, ?cpo
Delivery Manager = service delivery manager, agile delivery manager, ?delivery head

# Marketing
Digital Marketing Executive = digital marketing specialist, digital marketer, digital marketing manager, digital marketing associate, digital marketing
Marketing Manager = head of marketing, marketing lead, marketing director, ?marketing
Social Media Manager = social media executive, social media specialist, social media marketing manager, ?social media, ?smm
SEO Specialist = seo executive, seo analyst, seo manager, search engine optimization specialist, ?seo
Marketing Executive = marketing associate, marketing coordinator, marketing specialist, marketing assistant
Performance Marketing Manager = ppc specialist, paid media specialist, google ads specialist, media buyer, performance marketer, ?ppc, ?sem, ?google ads
Product Marketing Manager = product marketer, product marketing specialist, ?pmm
Brand Manager = brand executive, assistant brand manager, brand strategist, ?branding
Content Marketing Manager = content marketer, content marketing specialist, ?content marketing
Growth Manager = growth marketing manager, growth hacker, growth marketer, head of growth, growth lead, ?growth
Email Marketing Specialist = email marketing manager, crm marketing manager, lifecycle marketing manager, retention marketing manager
Marketing Analyst = marketing analytics manager, campaign analyst
Public Relations Manager = pr executive, pr manager, public relations officer, public relations specialist, ?pr
Communications Manager = corporate communications manager, communications officer, communications specialist, internal communications manager
Market Research Analyst = market researcher, consumer insights analyst, ?market research
Event Manager = event coordinator, event planner, event executive, events manager, ?events
Influencer Marketing Manager = influencer marketing executive, affiliate marketing manager, partnerships marketing manager
Marketing Operations Manager = marketing automation specialist, marketing technologist, marketing automation manager
Media Planner = media planning executive, media strategist
Chief Marketing Officer = cmo, vp of marketing

# Content and media
Content Writer = content developer, article writer, seo content writer, content executive, ?writer, ?writing, ?blogger
Video Editor = film editor, video producer, post production editor, ?premiere pro, ?video editing
Copywriter = copy writer, creative copywriter, ux writer
Content Creator = content specialist, video creator, youtuber, ?influencer
Technical Writer = documentation specialist, technical author, documentation engineer
Journalist = reporter, news reporter, correspondent, news writer
Editor = copy editor, managing editor, sub editor, editorial assistant, ?editing
Photographer = product photographer, wedding photographer, ?photography
Translator = interpreter, localization specialist, ?translation
Content Strategist = content manager, head of content
Proofreader = quality editor
Videographer = cinematographer, camera operator, cameraman
Sound Engineer = audio engineer, sound designer, music producer
Radio Presenter = tv presenter, news anchor, radio jockey, podcast host, ?rj, ?anchor
Script Writer = screenwriter, scriptwriter, creative writer
Producer = film producer, line producer, production assistant film, associate producer
VFX Artist = visual effects artist, compositor, ?vfx
Content Moderator = trust and safety analyst, content reviewer
Actor = voice actor, voice over artist, model and actor

# Sales
Sales Executive = sales associate b2b, sales officer, field sales executive, inside sales executive, sales specialist, ?sales
Business Development Executive = business development associate, business development representative, bde, bdr, ?bd
Sales Manager = territory sales manager, regional sales manager, head of sales, sales lead, asm
Account Executive = enterprise account executive, sales account executive, ?ae
Business Development Manager = bdm, head of business development, business development lead
Account Manager = key account manager, client servicing executive, strategic account manager, ?kam
Sales Representative = field sales representative, sales rep, outside sales representative
Sales Development Representative = inside sales representative, lead generation specialist, lead generation executive, sdr, ?lead generation
Area Sales Manager = zonal sales manager, area manager sales, district sales manager
Sales Engineer = pre sales engineer, solutions engineer, solution engineer, pre sales consultant, technical sales engineer, ?presales
Telecaller = telesales executive, telemarketer, telesales representative, tele caller, ?telecalling
Medical Representative = pharmaceutical sales representative, pharma sales executive, medical sales representative, ?mr
Sales Operations Analyst = revenue operations manager, sales operations manager, sales analyst, ?revops
Partnerships Manager = channel sales manager, partner manager, alliances manager, channel manager, ?partnerships
Sales Director = vp of sales, chief revenue officer, director of sales
Export Sales Manager = international sales manager, export manager
Sales Trainee = management trainee sales, sales intern

# Customer support
Customer Service Representative = customer service associate, customer associate, customer service executive, customer service agent, customer care executive, ?customer service, ?csr, ?customer care
Customer Support Executive = customer support specialist, customer support representative, customer support associate, support specialist, ?customer support
Call Center Agent = call centre executive, call center representative, bpo executive, voice process executive, contact center agent, ?bpo, ?call center, ?call centre
Technical Support Engineer = technical support specialist, technical support executive, support engineer, product support engineer, application support engineer, ?tech support, ?tse
Customer Success Manager = customer success associate, customer success specialist, client success manager, ?csm, ?customer success
Customer Service Manager = customer support manager, customer care manager, call center manager, head of customer support
Customer Service Team Leader = team leader bpo, call center supervisor, customer service supervisor
Customer Experience Manager = cx manager, customer experience specialist, ?cx
Chat Support Executive = live chat agent, email support executive, non voice process executive, chat process executive
Client Relationship Executive = client relations manager, customer relationship executive, customer relationship manager, ?cre, ?crm
Implementation Specialist = onboarding specialist, implementation consultant, implementation manager, implementation engineer
Complaints Handler = escalation specialist, grievance officer, complaints officer
Process Associate = back office executive, process executive, bpo associate, ?back office

# Finance and accounting
Accountant = general accountant, staff accountant, accounts executive, accounting associate, accounting, ?accounts, ?tally
Chartered Accountant = ?ca, ca article, articled assistant, certified public accountant, cpa, acca accountant
Financial Analyst = finance analyst, financial planning analyst, fp&a analyst, finance associate, ?finance, ?fpa, ?cfa
Accounts Assistant = accounting clerk, accounting assistant, account assistant, ?accounts clerk
Finance Manager = financial controller, finance director, finance controller, head of finance, fp&a manager
Auditor = internal auditor, audit associate, external auditor, audit manager, statutory auditor, ?audit
Tax Consultant = tax analyst, tax associate, tax accountant, tax manager, tax advisor, gst executive, ?tax, ?gst
Accounts Payable Specialist = accounts payable executive, accounts payable analyst, accounts payable clerk, ?ap, ?accounts payable
Accounts Receivable Specialist = accounts receivable executive, accounts receivable analyst, ?ar, ?accounts receivable
Bookkeeper = book keeper, bookkeeping assistant, ?bookkeeping
Investment Banking Analyst = investment banker, investment banking associate, m&a analyst, ?investment banking, ?ib
Equity Research Analyst = equity analyst, equity research associate, investment analyst, ?equity research
Chief Financial Officer = cfo, vp of finance
Accounting Manager = accounts manager finance, assistant controller, chief accountant
Payroll Specialist = payroll executive, payroll administrator, payroll analyst, payroll manager, ?payroll
Cost Accountant = cost and management accountant, management accountant, cost analyst, ?cma, ?icwa
Treasury Analyst = treasury manager, treasury associate, ?treasury
Company Secretary = corporate secretary, assistant company secretary, ?cs
Fund Accountant = fund accounting analyst, fund administrator, nav analyst
Portfolio Manager = fund manager, asset manager investments, investment manager

# Banking and insurance
Relationship Manager = relationship officer, personal banker, private banker, ?rm
Bank Teller = bank cashier, teller, bank clerk
Bank Officer = probationary officer, banking officer, bank executive, ?bank po, ?banking, ?bank
Branch Manager = bank branch manager, assistant branch manager, deputy branch manager
Loan Officer = credit officer, mortgage advisor, loan processor, home loan executive, mortgage loan officer, ?loans, ?mortgage
Credit Analyst = credit risk analyst, credit manager, underwriting analyst
Risk Analyst = risk manager, risk management analyst, operational risk analyst, market risk analyst, model validation associate, model validation analyst, ?risk
KYC Analyst = aml analyst, anti money laundering analyst, know your customer analyst, ?kyc, ?aml
Insurance Agent = insurance advisor, insurance sales agent, insurance broker, life insurance agent, ?insurance
Claims Adjuster = claims executive, claims handler, claims analyst, claims processor, claims manager, ?claims
Insurance Underwriter = underwriter, ?underwriting
Actuary = actuarial analyst, actuarial associate, actuarial data scientist, ?actuarial
Wealth Manager = financial advisor, financial adviser, financial planner, wealth advisor
Fraud Analyst = fraud investigator, fraud prevention analyst, ?fraud
Collections Officer = collection executive, collection manager, debt collector, collections agent, ?collections
Compliance Officer = compliance analyst, compliance manager, regulatory compliance officer, ?compliance
Trader = stock trader, equity dealer, commodity trader, ?trading
Trade Finance Officer = trade finance analyst, trade finance specialist

# Human resources
HR Executive = hr associate, hr officer, human resources executive, hr assistant, ?hr
Recruiter = talent acquisition specialist, technical recruiter, it recruiter, recruitment consultant, recruitment executive, talent acquisition executive, ?recruitment, ?hiring, ?ta
HR Manager = human resources manager, head of hr, hr lead, people manager hr, people operations manager
HR Generalist = human resources generalist, people operations specialist, ?generalist
HR Business Partner = human resources business partner, people partner, people business partner, hrbp
Talent Acquisition Manager = recruitment manager, head of talent acquisition, talent acquisition lead
Training and Development Manager = learning and development manager, l&d manager, learning and development specialist, training manager, ?l&d, ?lnd
Corporate Trainer = soft skills trainer, training specialist, training coordinator, process trainer
HR Operations Specialist = hr administrator, hr coordinator, hr operations executive, hr operations manager, hris analyst, ?hrms, ?hris
Compensation and Benefits Manager = compensation analyst, total rewards manager, compensation and benefits analyst, compensation manager, ?c&b
Employee Relations Manager = industrial relations manager, employee relations specialist, employee engagement manager
HR Analyst = people analytics analyst, workforce analyst, people analyst
Chief Human Resources Officer = chro, chief people officer, vp of people, hr director
Staffing Coordinator = recruiting coordinator, recruitment coordinator, staffing specialist, sourcing specialist talent

# Operations and supply chain
Operations Manager = head of operations, operations lead, business operations manager, director of operations, ?operations, ?ops
Operations Executive = operations associate, operations analyst, operations coordinator, business operations associate
Data Entry Operator = data entry clerk, data entry executive, data entry specialist, typist, ?data entry, ?typing
Administrative Assistant = admin assistant, admin executive, office assistant, administrative officer, administration assistant, ?admin, ?administration
Executive Assistant = personal assistant, assistant to ceo, personal secretary, ?ea, ?secretary
Office Manager = office administrator, admin manager, administration manager
Supply Chain Manager = supply chain lead, supply chain director, head of supply chain, ?supply chain, ?scm
Supply Chain Analyst = supply chain executive, supply chain specialist, supply chain planner, supply planner
Logistics Coordinator = logistics executive, logistics manager, logistics specialist, transport coordinator, ?logistics
Procurement Specialist = purchase executive, procurement officer, procurement executive, procurement analyst, purchasing agent, ?procurement, ?purchase
Procurement Manager = purchase manager, purchasing manager, category manager, sourcing manager, strategic sourcing manager
Warehouse Manager = warehouse supervisor, distribution center manager, warehouse operations manager
Inventory Manager = inventory controller, inventory analyst, inventory executive, stock controller, ?inventory
Demand Planner = demand planning analyst, demand planning manager, ?demand planning
Facilities Manager = facility manager, facilities coordinator, facility executive, ?facilities
Import Export Executive = export documentation executive, freight forwarder, customs broker, shipping coordinator, ?import export
Fleet Manager = fleet supervisor, transport manager, fleet coordinator
Virtual Assistant = remote assistant, ?va
General Manager = managing director, chief operating officer, coo, business head, ?gm

# Engineering
Mechanical Engineer = mechanical design engineer, graduate mechanical engineer, ?mechanical
Civil Engineer = graduate civil engineer, highway engineer, ?civil
Electrical Engineer = electrical design engineer, power systems engineer, ?electrical
Structural Engineer = structural design engineer, bridge engineer
Chemical Engineer = chemical process engineer, petrochemical engineer, ?chemical
Design Engineer = cad engineer, cad designer, product development engineer, solidworks designer, ?cad, ?solidworks, ?catia
Automobile Engineer = automotive engineer, vehicle engineer, automotive design engineer, ?automobile, ?automotive
Project Engineer = project engineering, graduate project engineer
Aerospace Engineer = aeronautical engineer, aircraft engineer, flight test engineer, avionics engineer, ?aerospace
Environmental Engineer = water engineer, wastewater engineer, environmental consultant
Instrumentation Engineer = control systems engineer, control engineer, controls engineer, instrumentation and control engineer, ?instrumentation
Automation Engineer = plc programmer, scada engineer, industrial automation engineer, plc engineer, ?plc, ?scada
HVAC Engineer = hvac design engineer, mep engineer, building services engineer, ?hvac, ?mep
Biomedical Engineer = medical device engineer, clinical engineer
Petroleum Engineer = drilling engineer, reservoir engineer, oil and gas engineer
Geotechnical Engineer = soil engineer, ?geotech
Marine Engineer = naval architect, ship engineer, marine technician
Mining Engineer = mine engineer, ?mining
Renewable Energy Engineer = solar engineer, solar design engineer, wind energy engineer, energy engineer, ?solar
CAE Engineer = fea engineer, simulation engineer, cfd engineer, stress engineer, ?ansys, ?cae
Materials Engineer = metallurgical engineer, metallurgist, materials scientist, ?metallurgy

# Manufacturing and quality
Production Engineer = manufacturing engineer, production planning engineer, ?production
Quality Engineer = quality control engineer, supplier quality engineer, qc engineer, quality assurance engineer manufacturing, ?quality
Production Manager = plant manager, manufacturing manager, factory manager, production lead
Maintenance Engineer = plant maintenance engineer, maintenance manager, ?maintenance
Machine Operator = cnc operator, production operator, plant operator, equipment operator
Production Supervisor = production shift supervisor, shift engineer, production team leader, manufacturing supervisor
Quality Inspector = quality control inspector, qc inspector, quality technician, quality controller
Process Engineer = process improvement engineer, process development engineer
CNC Machinist = machinist, cnc programmer, tool and die maker, cnc machinist operator, ?cnc
Industrial Engineer = lean manufacturing engineer, continuous improvement engineer, ?lean, ?six sigma
Production Worker = factory worker, assembly line worker, assembler, production associate, assembly operator, ?factory
Quality Manager = quality assurance manager, head of quality, quality control manager
Safety Officer = ehs manager, health and safety officer, hse officer, ehs specialist, safety manager, safety engineer, ?ehs, ?hse
Production Planner = ppc engineer, production planning executive, material planner
Tool Design Engineer = tool room engineer, mould designer, die design engineer
Manufacturing Technician = production technician, process technician, assembly technician, engineering technician
Textile Engineer = textile technologist, garment technologist
Packaging Engineer = packaging technologist, packaging specialist

# Software testing
QA Engineer = quality assurance engineer, software tester, test engineer, qa analyst, software quality engineer, software test engineer, qa tester, ?qa, ?testing, ?qa and testing, ?tester
Automation Test Engineer = sdet, software engineer in test, test automation engineer, qa automation engineer, automation tester, ?selenium, ?automation testing
Manual Tester = manual test engineer, manual qa tester, ?manual testing
Performance Test Engineer = performance tester, load test engineer, ?jmeter
QA Lead = test lead, qa manager, test manager
Mobile App Tester = mobile qa engineer, mobile test engineer
Game Tester = game qa tester, qa games tester
API Test Engineer = api tester, integration test engineer, ?postman
User Acceptance Tester = uat analyst, uat tester, ?uat
Test Analyst = software test analyst, system test analyst

# Healthcare
Registered Nurse = staff nurse, nurse, nursing officer, gnm nurse, bsc nurse, nursing, ?rn, ?gnm
Doctor = physician, medical officer, general practitioner, resident doctor, resident medical officer, hospitalist, ?mbbs, ?gp, ?md
Pharmacist = clinical pharmacist, hospital pharmacist, pharmacy manager, ?pharmacy, ?b pharm
Physiotherapist = physical therapist, physio, ?bpt
Medical Coder = medical billing specialist, medical biller, medical coding specialist, ?medical coding, ?medical billing
Lab Technician = laboratory technician, medical laboratory technician, medical lab technologist, pathology technician, ?mlt, ?dmlt
Nursing Assistant = certified nursing assistant, healthcare assistant, patient care assistant, ward assistant, ?cna, ?gda
Dentist = dental surgeon, dental officer, orthodontist, ?bds
Psychologist = clinical psychologist, counselling psychologist, psychotherapist, mental health counselor, ?psychology
Caregiver = carer, care assistant, home health aide, support worker, personal care assistant, ?care worker
ICU Nurse = critical care nurse, intensive care nurse, emergency nurse, theatre nurse, ot nurse
Nurse Practitioner = clinical nurse specialist, advanced nurse practitioner, ?np
Nursing Manager = nurse manager, nursing supervisor, head nurse, director of nursing, ward manager
Radiographer = x ray technician, radiology technician, radiologic technologist, mri technologist, ct technologist, sonographer
Dietitian = nutritionist, dietician, clinical dietitian, ?nutrition, ?diet
Surgeon = general surgeon, orthopaedic surgeon, cardiologist, anaesthetist, paediatrician, radiologist, psychiatrist
Paramedic = emergency medical technician, ambulance technician, ?emt
Hospital Administrator = healthcare administrator, hospital manager, clinic manager, practice manager, healthcare manager
Pharmacy Technician = pharmacy assistant, dispenser
Occupational Therapist = speech therapist, speech language pathologist, respiratory therapist
Optometrist = optician, ophthalmic technician
Medical Assistant = clinical assistant, dental assistant, medical receptionist, dental hygienist

# Science and research
Research Scientist = scientist, r&d scientist, researcher, ?research
Research Assistant = research associate, ?junior research fellow, project assistant research, research intern, ?jrf, ?ra
Research Engineer = r&d engineer, research and development engineer
Clinical Research Associate = clinical trial associate, clinical research coordinator, clinical trial coordinator, clinical research executive, cra, ?clinical research
Chemist = analytical chemist, qc chemist, formulation scientist, chemistry analyst, synthetic chemist, ?chemistry
Microbiologist = microbiology analyst, qc microbiologist, ?microbiology
Biotechnologist = biotech scientist, molecular biologist, biologist, life science researcher, ?biotech, ?biology
Postdoctoral Researcher = postdoctoral fellow, postdoctoral research associate, postdoc, research fellow, ?post doc
PhD Researcher = phd student, doctoral researcher, doctoral candidate, phd position, phd, ?doctorate
Bioinformatics Scientist = bioinformatician, bioinformatics analyst, computational biologist, ?bioinformatics
Laboratory Assistant = lab assistant, lab analyst, laboratory analyst, ?laboratory
Clinical Data Manager = clinical data analyst, clinical data coordinator, clinical sas programmer, ?sas
Regulatory Affairs Specialist = regulatory affairs associate, regulatory affairs manager, regulatory affairs executive, ?regulatory affairs
Drug Safety Associate = pharmacovigilance associate, pharmacovigilance scientist, drug safety specialist, ?pharmacovigilance
Medical Writer = scientific writer, regulatory writer
Physicist = medical physicist, research physicist, ?physics
Environmental Scientist = ecologist, climate scientist, conservation scientist
Geologist = geoscientist, geophysicist, hydrologist, ?geology
Economist = economic analyst, econometrician, research economist, ?economics
Agronomist = agriculture officer, agricultural scientist, crop scientist, ?agriculture
Food Technologist = food scientist, food safety officer, food quality executive, ?food technology

# Education
Teacher = school teacher, secondary school teacher, high school teacher, middle school teacher, ?teaching, ?b ed
Primary School Teacher = elementary school teacher, primary teacher, prt teacher, ?prt
Assistant Professor = professor, associate professor, faculty member, ?faculty, ?college teacher
Lecturer = university lecturer, senior lecturer, guest lecturer, teaching fellow
Tutor = online tutor, home tutor, private tutor, academic tutor, ?tuition
Preschool Teacher = kindergarten teacher, nursery teacher, early childhood educator, early years practitioner, ?montessori
English Teacher = esl teacher, english tutor, tefl teacher, english trainer, ?ielts
Maths Teacher = math teacher, mathematics teacher, math tutor
Science Teacher = physics teacher, chemistry teacher, biology teacher
Computer Science Teacher = coding instructor, computer teacher, programming instructor, technical trainer
Special Education Teacher = special educator, sen teacher, learning support assistant, ?sen
School Principal = headteacher, vice principal, head teacher, principal school, ?principal
Academic Counsellor = academic counselor, admission counsellor, admissions counselor, education counsellor, student counsellor, school counselor, career counsellor
Instructional Designer = curriculum developer, e learning developer, learning experience designer, curriculum designer
Teaching Assistant = teacher assistant, classroom assistant, teaching aide
Physical Education Teacher = pe teacher, sports coach, sports teacher, ?pet
Librarian = library assistant, assistant librarian, ?library
Academic Coordinator = education coordinator, programme coordinator education, academic manager, education manager
Music Teacher = art teacher, dance teacher, drama teacher

# Law and policy
Lawyer = attorney, advocate, solicitor, barrister, associate attorney, litigation associate, ?law, ?llb
Legal Counsel = corporate counsel, in house counsel, general counsel, corporate lawyer, legal advisor, legal manager
Legal Associate = legal executive, legal officer, legal analyst, law associate, ?legal
Paralegal = legal assistant, legal secretary, law clerk, litigation paralegal
Contract Manager = contracts manager, contract specialist, contract administrator, contract analyst, ?contracts
Policy Analyst = public policy analyst, policy advisor, policy associate, policy officer, public policy associate, ?policy
Patent Analyst = patent agent, patent attorney, patent engineer, ip associate, intellectual property analyst, ?patent, ?ipr
Public Policy Manager = government affairs manager, government relations manager, head of public policy
Judge = magistrate, judicial officer, ?judiciary
Law Professor = law lecturer, law teacher, law fellow
Legal Intern = law intern, legal trainee, trainee solicitor
Legal Operations Manager = legal operations specialist, legal project manager
Mediator = arbitrator, ombudsman

# Government and non-profit
Social Worker = community worker, case worker, case manager, youth worker, ?social work, ?msw
Programme Officer = program officer, program coordinator, programme coordinator, project officer, programme associate, ?ngo
Government Officer = administrative officer government, civil servant, section officer, public administrator, ?government, ?civil services, ?ias, ?upsc
Fundraising Manager = fundraiser, donor relations manager, fundraising officer, development officer fundraising, ?fundraising
Grants Manager = grant writer, grants officer, grant manager, ?grants
Community Manager = community engagement manager, community outreach coordinator, community organizer, community specialist
Monitoring and Evaluation Officer = monitoring and evaluation specialist, monitoring evaluation manager, impact analyst, ?m&e, ?mel
Police Officer = police constable, detective, sub inspector, law enforcement officer, ?police
Urban Planner = town planner, city planner, transport planner, ?planning
Sustainability Manager = esg analyst, sustainability consultant, sustainability analyst, esg manager, ?esg, ?sustainability, ?csr manager
Volunteer Coordinator = volunteer manager
Firefighter = fire officer, fire safety officer, fireman
Public Health Officer = public health specialist, community health worker, health educator, epidemiologist, ?public health
Clerk = government clerk, lower division clerk, office clerk, filing clerk, ?ldc
Armed Forces Officer = army officer, navy officer, air force officer, ?army, ?defence

# Hospitality and travel
Chef = sous chef, chef de partie, commis chef, demi chef, chef de cuisine, ?culinary
Hotel Manager = hotel general manager, resort manager, assistant hotel manager, ?hotel, ?hospitality
Waiter = waitress, server restaurant, restaurant server, food and beverage associate, f&b associate, steward, waiting staff
Restaurant Manager = assistant restaurant manager, food and beverage manager, f&b manager, cafe manager, ?restaurant
Receptionist = front desk executive, front office executive, front desk agent, front desk receptionist, ?reception, ?front desk, ?front office
Cook = line cook, kitchen helper, prep cook, kitchen assistant, kitchen porter
Head Chef = executive chef, kitchen manager
Barista = coffee barista, cafe staff, ?coffee
Bartender = mixologist, bar staff, bar manager, ?bar
Pastry Chef = baker, pastry cook, cake decorator, ?baking, ?bakery
Housekeeper = housekeeping attendant, room attendant, housekeeping supervisor, housekeeping staff, ?housekeeping
Cabin Crew = flight attendant, air hostess, ?airline
Travel Consultant = travel agent, travel executive, tour consultant, tour operator, visa consultant, ?travel, ?tourism
Tour Guide = tour manager, tourist guide
Front Office Manager = front desk manager, guest relations manager, front desk supervisor
Guest Relations Executive = guest service agent, guest services associate, concierge, ?guest relations
Banquet Manager = catering manager, banquet coordinator, catering assistant, ?catering
Airport Ground Staff = airport customer service agent, ground staff, airline ticketing agent, ?airport
Pilot = commercial pilot, first officer pilot, drone pilot, airline captain, ?aviation
Fitness Trainer = personal trainer, gym trainer, yoga instructor, yoga teacher, fitness instructor, ?gym, ?yoga

# Retail
Sales Associate = retail sales associate, shop assistant, store associate, retail associate, retail assistant, salesperson, sales assistant, front end associate, salesfloor associate, salesman, front end team member, ?retail, ?shop
Store Manager = retail manager, shop manager, retail store manager, assistant store manager, showroom manager, front end manager
Cashier = retail cashier, store cashier, front end cashier, checkout operator, ?billing
Retail Supervisor = store supervisor, floor manager, front end supervisor, shift lead retail, front end coordinator, retail team leader
Visual Merchandiser = visual merchandising manager, window dresser, ?vm
Merchandiser = retail merchandiser, fashion merchandiser, merchandise planner, merchandising manager, apparel merchandiser, ?merchandising
Stock Clerk = store keeper, stock associate, shelf stacker, storekeeper, store executive, ?stock
Ecommerce Executive = ecommerce manager, ecommerce specialist, marketplace manager, amazon listing specialist, ecommerce associate, ?ecommerce, ?amazon
Retail Buyer = fashion buyer, assistant buyer, buyer, ?buying
Beauty Advisor = beauty consultant, makeup artist, cosmetics consultant, ?makeup
Hairdresser = hair stylist, hairstylist, barber, beautician, ?salon
Area Manager = cluster manager retail, regional manager, district manager, multi unit manager
Customer Advisor = client advisor, fashion consultant, store greeter
Butcher = meat cutter, fishmonger, deli clerk

# Trades and logistics
Driver = car driver, cab driver, chauffeur, personal driver, bus driver, taxi driver, van driver, ?driving
Delivery Driver = delivery executive, courier, delivery boy, delivery associate, delivery partner, ?delivery
Truck Driver = cdl driver, hgv driver, lorry driver, lgv driver, trailer driver, front end driver, ?hgv, ?cdl
Electrician = industrial electrician, wireman, electrical technician, ?iti electrician
Warehouse Associate = warehouse worker, warehouse operative, picker packer, picker, packer, warehouse assistant, warehouse executive, package handler, material handler, ?warehouse
Mechanic = auto mechanic, automotive technician, diesel mechanic, vehicle technician, motor mechanic, car mechanic, industrial mechanic, bike mechanic
Plumber = pipefitter, pipe fitter, plumbing technician, ?plumbing
Welder = fabricator, welding technician, tig welder, ?welding, ?fitter
Carpenter = joiner, cabinet maker, furniture maker, ?carpentry
Maintenance Technician = facilities technician, building maintenance technician, handyman, multi technician, maintenance fitter
HVAC Technician = ac technician, refrigeration technician, air conditioning technician
Forklift Operator = forklift driver, reach truck operator, ?forklift
Security Guard = security officer, security supervisor, watchman, bouncer, ?guard
Cleaner = janitor, custodian, cleaning operative, office boy, housekeeping cleaner, ?cleaning
Heavy Equipment Operator = crane operator, excavator operator, loader operator, front end loader operator, front end loader, skid steer operator, bulldozer operator
Field Service Engineer = field service technician, service engineer, field engineer, service technician, installation engineer, ?field service
Painter = house painter, spray painter, ?painting
Tailor = sewing machine operator, seamstress, dressmaker, ?stitching
Gardener = landscaper, groundskeeper, horticulturist, ?gardening
Solar Installer = solar technician, solar panel installer

# Real estate and construction
Architect = project architect, design architect, building architect, architectural designer, architectural assistant, ?architecture, ?b arch
Site Engineer = construction site engineer, civil site engineer, site civil engineer
Real Estate Agent = property consultant, real estate consultant, estate agent, realtor, real estate broker, real estate sales executive, letting agent, ?real estate
Construction Manager = construction project manager, site manager, building manager construction, ?construction
Quantity Surveyor = estimator, estimation engineer, cost estimator, billing engineer, ?qs
Site Supervisor = construction supervisor, foreman, civil supervisor, site foreman
Property Manager = estate manager, building manager, lettings manager, community association manager
Draughtsman = draftsman, autocad draftsman, cad technician, cad operator, drafter, ?autocad, ?drafting
Construction Worker = construction labourer, labourer, laborer, general labourer, ?labour
Land Surveyor = surveyor, survey engineer, ?surveying
BIM Modeler = bim engineer, bim coordinator, bim manager, revit modeler, ?bim, ?revit
Landscape Architect = landscape designer
Planning Engineer = project planning engineer, project scheduler, primavera planner, ?primavera
Mason = bricklayer, plasterer, tiler, stonemason
Roofer = roofing contractor, scaffolder, glazier
Building Inspector = construction inspector, building surveyor, home inspector
Leasing Consultant = leasing manager, leasing agent, leasing executive
Real Estate Analyst = real estate associate, property valuer, real estate appraiser, valuation analyst
`;
const cat_ALSO = new Map(), cat_FIELD = new Map(), cat_SEARCH_ONLY = new Set();
const ROLE_FIELDS = cat_TEXT.trim().split(/\n\s*\n/).map(block => {
  const [head, ...lines] = block.split("\n"), name = head.slice(2);
  return { name, roles: lines.map(line => {
    const [role, rest = ""] = line.split(/ = (.*)/), words = rest.split(", ").filter(Boolean);
    cat_FIELD.set(role, name); cat_ALSO.set(role, words.map(word => word.replace("?", "")));
    for (const word of words) if (word[0] === "?") cat_SEARCH_ONLY.add(role + "|" + word.slice(1));
    return role;
  }) };
});

/* ---------- one way of writing titles ---------- */
const cat_SWAPS = [
  [/\\/g, ""], [/_/g, " "], [/\((?:[mwfhdxv]|div\.?|all genders|gn)(?:\s*[\/,|*]\s*(?:[mwfhdxv]|div\.?))*\)|\b[mwfh]\s*\/\s*[mwfhxd](?:\s*\/\s*(?:[dx]|div\.?))?(?![\w+])|\(all genders\)/g, " "],
  [/\*in(nen)?\b|:in\b/g, ""], [/c\s*\/\s*c\+\+|c\+\+|\bcpp\b/g, " cpp "], [/\bc#|\bcsharp\b/g, " csharp "], [/\basp\.?\s?net\b|\.net\b|\bdot ?net\b/g, " dotnet "],
  [/\breact[ -]native\b/g, "reactnative"], [/\b(react|vue|angular|node|next|nest|express)[. -]?js\b/g, "$1js"], [/\breactjs\b/g, "react"], [/\bvuejs\b/g, "vue"], [/\bangularjs\b/g, "angular"], [/\bnode\b/g, "nodejs"], [/\bjava script\b/g, "javascript"], [/\btype script\b/g, "typescript"], [/\bspring ?boot\b|\bspring security\b/g, "spring"],
  [/\bfull[ -]?stack/g, "fullstack"], [/\bfront[ -]?ends?\b/g, "frontend"], [/\bback[ -]?ends?\b/g, "backend"], [/\bdev[ -](sec[ -]?)?ops\b/g, "devops"], [/\bdevsecops\b/g, "devops"],
  [/\bon[ -]site\b/g, "onsite"], [/\bmachine[ -]learning\b/g, "ml"], [/\bartificial intelligence\b|\bki\b|\bia\b/g, "ai"], [/\bgen(erative)?[ -]?ai\b/g, "genai"], [/\bml ?ops\b/g, "mlops"], [/\bllm ?ops\b/g, "llmops"], [/\bnatural language processing\b/g, "nlp"],
  [/\bquality assurance\b/g, "qa"], [/\buser experience\b/g, "ux"], [/\buser interface\b/g, "ui"], [/\bhuman resources?\b/g, "hr"], [/\be[ -]commerce\b/g, "ecommerce"], [/\br ?(&|and) ?d\b/g, "rnd"], [/\bfp ?& ?a\b/g, "fpa"], [/\bl ?& ?d\b/g, "learning and development"], [/\bf ?& ?b\b/g, "food and beverage"], [/\bm ?& ?a\b/g, "mna"],
  [/\bhelp desk\b/g, "helpdesk"], [/\bcyber[ -]security\b/g, "cybersecurity"], [/\bcall cent(er|re)\b/g, "callcenter"], [/\bdata cent(er|re)s?\b/g, "datacenter"], [/\bpre[ -]sales\b/g, "presales"], [/\btele[ -](caller|sales)\b/g, "tele$1"], [/\bprogramme\b/g, "program"], [/\bcounsellor\b/g, "counselor"], [/\bcounselling\b/g, "counseling"], [/\bjewelry\b/g, "jewellery"], [/\bmaths\b|\bmathematics\b/g, "math"],
  [/\bsdet\b/g, "software engineer intest"], [/\bin test\b/g, "intest"], [/\bsde\b|\bsse\b|\bswe\b|\bsoftwareentwickl\w+|\bszoftverfejleszto\b/g, "software developer"], [/\bsre\b/g, "site reliability engineer"], [/\bsw\b/g, "software"],
  [/\w*entwickler\w*|\bentwicklung\b|\bdeveloppeu\w+|\bdesenvolvedor\w*|\bprogramista\b|\bfejleszto\b|\bprogrammierer\w*|\bdesarrollador\w*/g, word => /hardware/.test(word) ? "hardware developer" : "developer"], [/\bingenieur\w*|\bingenier\w+|\beng(?:g|r)?\b|\bengieer\b/g, "engineer"],
  [/\bkey accounts\b/g, "key account"], [/\bmgr\b/g, "manager"], [/\breps?\b/g, "representative"], [/\bvice president\b/g, "vp"], [/\basst\b/g, "assistant"], [/\bexec\b/g, "executive"], [/\badmin\b/g, "administrator"], [/\bsecurity clearance\b|\bclearance required\b/g, " "],
  [/\b(software|web|apps?|application|mobile|frontend|backend|fullstack|games?|java|python|ai|ml|cloud|android|ios) development\b/g, "$1 engineer"],
];
const cat_plain = text => String(text ?? "").normalize("NFKD").replace(/\p{M}/gu, "").toLowerCase().replace(/ł/g, "l").replace(/ß/g, "ss");
/** Lower case, one spelling per thing, " | " between the parts of a title. */
function cat_tidy(text) {
  let s = " " + cat_plain(text).replace(/[’']s\b/g, "s") + " ";
  for (const [from, to] of cat_SWAPS) s = s.replace(from, to);
  return s.replace(/\s+[-–—]+\s*|\s*[-–—]+\s+|[,;:|()[\]{}•·–—!?"“”]+|\s(?:at|for|with|in|of|mit|bei|im|on)\s(?=\S)/g, " | ").replace(/[&\/+]/g, " and ").replace(/[^\p{L}\p{N}|]+/gu, " ").replace(/(\| ?)+/g, "| ").replace(/^[\s|]+|[\s|]+$/g, "").replace(/\s+/g, " ");
}
const cat_ENGINEER = new Set("engineering developer developers engineers programmer programmers programming coder coding devs dev".split(" "));
const cat_FORMS = { accounting: "accountant", nursing: "nurse", nurses: "nurse", design: "designer", analytics: "analyst", analysis: "analyst", science: "scientist", management: "manager", teaching: "teacher", editing: "editor", recruiting: "recruiter", recruitment: "recruiter", writing: "writer", testing: "tester", consulting: "consultant", merchandising: "merchandiser", administrative: "administrator", administration: "administrator", waitress: "waiter", jewelry: "jewellery", electronic: "electronics", engineer: "engineer" };
function cat_stem(word) {
  if (cat_ENGINEER.has(word)) return "engineer";
  if (word === "accounts") return word; // "Accounts Executive" keeps the books, "Account Executive" sells
  if (Object.hasOwn(cat_FORMS, word)) return cat_FORMS[word];
  if (word.length > 4 && word.endsWith("ies")) word = word.slice(0, -3) + "y";
  else if (word.length > 3 && word.endsWith("s") && !/(ss|us|is|ics)$/.test(word)) word = word.slice(0, -1);
  return Object.hasOwn(cat_FORMS, word) ? cat_FORMS[word] : word;
}
const cat_words = part => part.split(" ").filter(Boolean).map(cat_stem).filter((word, i, all) => word !== all[i - 1]);
const cat_LEVEL = /^(senior|sr|junior|jr|entry|level|mid|middle|fresher|freshers|intern|internship|trainee|graduate|experienced|i|ii|iii|iv|l\d|\d+)$/;
const cat_SKIP = new Set("senior sr junior jr mid middle entry level lead principal staff associate chief trainee intern internship graduate i ii iii iv 1 2 3 4 global regional remote contract technical software expert experienced student temporary advanced applied team group international".split(" "));
const cat_HEADS = new Set("manager supervisor director recruiter engineer analyst scientist architect designer technician administrator coordinator executive officer assistant teacher trainer writer editor operator driver representative planner buyer accountant nurse lawyer instructor professor lecturer inspector auditor clerk practitioner educator tester agent advisor marketer therapist researcher surgeon salesperson".split(" "));
const cat_strip = words => { const left = words.filter(word => !cat_LEVEL.test(word)); return left.length ? left : words; };
const cat_titles = new Map();
function cat_title(text) {
  let made = cat_titles.get(text);
  if (!made) { const s = cat_tidy(text).replace(/(^|\| )((?:(?:senior|deputy|assistant|associate|general) )*(?:manager|director)) (?=[^|\s])/g, "$1$2 | "); made = { s, parts: s.split(" | ").map(cat_words).filter(part => part.length) }; if (cat_titles.size > 6000) cat_titles.clear(); cat_titles.set(text, made); }
  return made;
}
/** Do these words stand together in the title, as the job itself and not as part of another job? */
function cat_phrase(want, title) {
  const head = want.at(-1);
  for (const part of title.parts) for (let from = 0; from < part.length; from++) {
    if (part[from] !== want[0]) continue;
    let at = from, ok = true;
    for (let i = 1; i < want.length && ok; i++) {
      at++;
      for (let and = 0; at < part.length && part[at] !== want[i];) { if (part[at] === "and") and = 3; else if (cat_SKIP.has(part[at])); else if (and-- <= 0) break; at++; }
      ok = part[at] === want[i];
    }
    if (ok && !(cat_HEADS.has(part[at + 1]) && part[at + 1] !== head)) return true;
  }
  // "Manager, Growth Marketing" and "Nurse - Paediatrics": the job first, then what kind.
  if (want.length > 1) for (let i = 0; i + 1 < title.parts.length; i++) {
    const part = title.parts[i];
    if (part.at(-1) !== head || !part.slice(0, -1).every(word => cat_SKIP.has(word) || word === "assistant" || word === "deputy")) continue;
    const next = title.parts[i + 1].filter(word => !cat_SKIP.has(word) || want.includes(word));
    if (want.slice(0, -1).every((word, j) => next[j] === word)) return true;
  }
  // "Head of Product"
  if (want.of) return title.parts.some((part, i) => part.at(-1) === want[0] && title.parts[i + 1] && want.slice(1).every((word, j) => title.parts[i + 1][j] === word));
  return false;
}

/* ---------- work whose titles vary too much for words alone ---------- */
const cat_has = source => { const re = new RegExp(`\\b(?:${source.replace(/DEV/g, "(?:engineer|engineers|engineering|developer|developers|development|programmer|programmers|programming)")})\\b`); return s => re.test(s); };
const cat_dev = cat_has("DEV"), cat_soft = cat_has("DEV|software|web|architect|react|angular|vue|javascript|typescript|html"), cat_front = cat_has("frontend"), cat_back = cat_has("backend"), cat_full = s => /\bfullstack/.test(s) && !/\b(qe|recruiter)\b/.test(s);
const cat_shop = cat_has("cashier|retail|store|loader|load|cdl|driver|clerk|salesfloor|merchandise|bagger|supervisor|coordinator|customer service|treasury|collections?|production|manufacturing|molding|moulding|pcba|process|technician|mechanic|meccanico|chip|asic|rtl|analoge?|hardware|semiconductor|halbleiter|launch|operator|department");
const cat_boss = s => /\b(engineering|development|science|engineer) manager\b|\bmanager \| (?:applied )?(?:\w+ )?(?:software |data )?engineering\b|\b(project|product|program|marketing) manager\b|\brecruiter\b|\bhead \| engineering\b/.test(s);
const cat_lang = { java: cat_has("java|spring|j2ee"), python: cat_has("python|django|flask|fastapi"), js: cat_has("javascript|typescript|nodejs|react|angular|vue|nextjs|nestjs|expressjs"), node: cat_has("nodejs|nestjs|expressjs"), net: cat_has("dotnet|csharp"), php: cat_has("php|laravel|magento|symfony"), go: s => /\bgolang\b|\bgo (and \w+ )?(engineer|developer|backend)|\| go( \||$)/.test(s), other: cat_has("ruby|rails|scala|rust|kotlin|elixir") };
const cat_ui = cat_has("react|angular|vue|svelte|nextjs|html|css|ui DEV|ui and ux DEV|ux and ui DEV");
const cat_mobile = s => /\b(mobile|android|ios|flutter|reactnative|swift)\b/.test(s) && cat_dev(s);
const cat_code = s => cat_dev(s) || cat_full(s) || /\bsoftware\b/.test(s);
const cat_frontend = s => cat_front(s) && cat_soft(s) && !cat_shop(s) || cat_ui(s) && cat_code(s) || cat_full(s);
const cat_backend = s => cat_back(s) && cat_soft(s) && !cat_shop(s) || cat_full(s) || cat_dev(s) && !cat_front(s) && !cat_mobile(s) && (cat_lang.java(s) || cat_lang.python(s) || cat_lang.node(s) || cat_lang.net(s) || cat_lang.php(s) || cat_lang.go(s) || cat_has("ruby|rails|scala")(s));
const cat_llm = cat_has("genai|llms?|rag|agentic|slm|gpt|ai agents?|agents?|prompt"), cat_ai = s => /\b(ai|genai|llms?|agentic|rag)\b/.test(s) || /\bsoftware engineer \| agent\b/.test(s), cat_learn = cat_has("ml|mlops|deep learning|neural|computer vision|reinforcement learning");
const cat_office = cat_has("legal|law|tax|sales|marketing|recruiter|governance|project support|demo experience|project manager|estate");
const cat_study = cat_has("intern|internship|fellowship|graduate|co op|thesis|masterand|student");
const cat_dataEng = s => !/\bdatacenter\b/.test(s) && (/\bdata (?:(?:platform|warehouse|pipeline|integration|migration|infrastructure|science|analytics|analyst) )?(?:and \w+ )?(engineer|engineering|engineers)\b/.test(s) || /\b(databricks|databrick|snowflake|spark|etl|hadoop|data warehouse|big data)\b/.test(s) && cat_dev(s));
const cat_RULES = {
  "Software Engineer": s => !/\b(intest|qa|sales|hardware|test engineer|testing)\b|(?<!and )\btester\b/.test(s) && (/\bsoftware\b/.test(s) && cat_dev(s) || /\bsoftware and\b.*\bengineer/.test(s) || cat_frontend(s) || cat_backend(s) || cat_mobile(s) || cat_dev(s) && (cat_lang.js(s) || cat_lang.other(s) || /\b(cpp|web|low code|application developer|programmer analyst)\b/.test(s)) || /\| developer\b|^developer\b|(^|\| |computer )programmers?( \||$)/.test(s)),
  "Full Stack Developer": s => cat_full(s) || cat_front(s) && cat_back(s) && cat_soft(s) && !cat_shop(s),
  "Frontend Developer": cat_frontend,
  "Backend Developer": cat_backend,
  "Web Developer": s => /\b(web|website|webflow|wordpress|shopify)\b/.test(s) && cat_dev(s) || cat_frontend(s),
  "Java Developer": s => cat_lang.java(s) && (cat_code(s) || cat_back(s)),
  "Python Developer": s => cat_lang.python(s) && cat_code(s),
  "React Developer": s => /\b(react|nextjs)\b/.test(s) && cat_code(s),
  "JavaScript Developer": s => cat_lang.js(s) && cat_code(s),
  "Node.js Developer": s => cat_lang.node(s) && cat_code(s),
  ".NET Developer": s => cat_lang.net(s) && cat_code(s),
  "Android Developer": s => /\bandroid\b|\bkotlin\b.*\bmobile\b|\bmobile\b.*\bkotlin\b/.test(s) && cat_dev(s),
  "iOS Developer": s => /\b(ios|swift|swiftui)\b/.test(s) && cat_dev(s),
  "Mobile App Developer": cat_mobile,
  "Flutter Developer": s => /\b(flutter|dart)\b/.test(s) && cat_dev(s),
  "PHP Developer": s => cat_lang.php(s) && cat_code(s),
  "C++ Developer": s => /\bcpp\b/.test(s) && cat_code(s),
  "Go Developer": s => cat_lang.go(s) && cat_code(s),
  "Salesforce Developer": s => /\b(salesforce|apex)\b/.test(s) && cat_code(s),
  "Software Architect": s => /\barchitects?\b/.test(s) && /\b(software|fullstack|frontend|backend|java|dotnet|platform|application|enterprise|technical|microservices)\b/.test(s) && !/\b(landscape|naval|data architect|security architect|solutions? architect)\b/.test(s),
  "Data Analyst": s => !/\b(analytics|analyst|analysis) (engineer|engineering|manager|scientist)\b/.test(s) && /\bdata (?:and \w+ )?(analyst|analysts|analytics|analysis)\b|\b(analytics|reporting|insights) (analyst|associate|intern)\b|\banalyst \| data\b/.test(s),
  "Data Scientist": s => /\bdata (?:and applied )?(scientists?|science)\b/.test(s) && !cat_boss(s) || /\bdecision scientist\b/.test(s),
  "Data Engineer": cat_dataEng,
  "Machine Learning Engineer": s => cat_learn(s) && (cat_dev(s) || cat_study(s) && !cat_office(s)),
  "AI Engineer": s => cat_ai(s) && !cat_office(s) && (cat_dev(s) || cat_study(s) || /\bai (intern|specialists?)\b/.test(s)),
  "Generative AI Engineer": s => cat_llm(s) && cat_ai(s) && !cat_office(s) && (cat_dev(s) || cat_study(s) || /\bspecialists?\b/.test(s)),
  "AI Research Scientist": s => (cat_ai(s) || cat_learn(s)) && /\b(research|researcher|scientist|postdoc|postdoctoral|phd|fellow)\b/.test(s) && !/\bdata scientist\b|\bmarket research\b/.test(s) && !cat_office(s),
  "MLOps Engineer": s => /\b(mlops|llmops|ai ops|ml platform|ml infrastructure|ml workload)\b/.test(s),
  "Computer Vision Engineer": s => /\b(computer vision|image processing|perception|vlm|vision language)\b/.test(s) && (cat_dev(s) || cat_study(s) || /\bresearch/.test(s)),
  "NLP Engineer": s => /\b(nlp|nlg|conversational)\b/.test(s) && cat_dev(s),
  "AI Architect": s => (cat_ai(s) || cat_learn(s)) && /\barchitects?\b/.test(s),
  "Business Intelligence Analyst": s => /\b(bi|business intelligence|power bi|tableau|looker)\b/.test(s) && /\b(analyst|developer|engineer|associate|specialist|consultant|intern)\b/.test(s),
  "Statistician": s => /\b(bio)?statistic(ian|al)s?\b/.test(s),
  "DevOps Engineer": s => /\b(devops|site reliability|release engineer|cloudops|ci and cd|kubernetes|terraform)\b/.test(s) && !cat_full(s),
  "Cloud Engineer": s => !/\b(civil|sales|rail|water)\b/.test(s) && (/\b(cloud|multicloud|cloudops)\b/.test(s) && (cat_dev(s) || /\badministrator\b/.test(s)) || /\b(aws|azure|gcp) (?:\w+ )?(engineer|developer|administrator)\b|\bsoftware engineer \| (?:\w+ )?infrastructure\b/.test(s)),
  "Site Reliability Engineer": s => /\bsite reliability\b/.test(s),
  "Platform Engineer": s => /\b(platform|infrastructure|kubernetes) (?:and \w+ )?(engineer|engineering)\b|\bengineer \| (?:\w+ ){0,2}(platform|infrastructure|kubernetes)\b/.test(s) && !/\b(civil|rail|water)\b/.test(s),
  "Systems Engineer": s => /\bsystems? (?:and \w+ )?engineer\b/.test(s) && !/\b(power|control|embedded) systems? engineer\b/.test(s),
  "Security Engineer": s => /\b(security|cybersecurity|cyber|infosec|appsec)\b/.test(s) && cat_dev(s) && !/\b(guard|data engineer|sales engineer|food security)\b/.test(s),
  "Cybersecurity Analyst": s => /\b(security|cybersecurity|cyber|infosec|threat|soc)\b/.test(s) && /\b(analyst|associate|specialist|consultant)\b/.test(s) && !/\b(guard|data analyst|food security|social security|securities)\b/.test(s),
  "Penetration Tester": s => /\b(penetration|pentest\w*|ethical hack\w*|red team|offensive security)\b/.test(s),
  "Security Guard": s => /\bsecurity (guard|officer|supervisor|watchman)s?\b|\b(watchman|bouncer)\b/.test(s) && !/\b(information|cyber|cybersecurity|chief|it|network|data)\b/.test(s),
  "Embedded Software Engineer": s => /\b(embedded|firmware|rtos|autosar|automotive (?:\w+ )?software|flight control software|inverter software|drive software)\b/.test(s) && (cat_dev(s) || cat_study(s)),
  "VLSI Design Engineer": s => /\b(vlsi|rtl|asic|chip design|ic design)\b/.test(s) && /\b(engineer|designer|lead|intern)\b/.test(s),
  "QA Engineer": s => !/\b(penetration|laboratory|pharma\w*|chemist|microbiolog\w+|food|clinical|drug)\b/.test(s) && /\b(qa|qe|intest|software tester|ui test|automation testing|software testing|(?:software|system|automation|manual) test|software quality)\b|\b(developer|engineer) and tester\b|\btest (?:and \w+ )?(engineer|analyst|lead)\b|^testers?$/.test(s) && !/\bqa manager\b/.test(s),
  "Automation Test Engineer": s => /\b(intest|test automation|automation test(?:er|ing)?|qa automation)\b/.test(s),
  "Automation Engineer": s => /\b(automation|plc|scada) (?:software |systems )?(engineer|developer|programmer)\b/.test(s) && !/\b(test|qa|marketing)\b/.test(s),
  "Forward Deployed Engineer": s => /\b(forward deployed|fde)\b/.test(s),
  "Engineering Manager": s => !/\b(business|sales|civil|learning|community|process) (engineering|development) manager\b/.test(s) && /\b(engineering|software development|platform|ml|ai|data science) (?:team )?manager\b|^development manager\b|^(?:manager|head|director|vp) \| (?:(?:applied|software|ai|data|platform|product|ml) )*(engineering|engineers?|architects)\b|^engineering manager\b/.test(s),
  "Technical Lead": s => /\b(tech|technical) (lead|leader)\b|\blead (?:software |frontend |backend |fullstack |java )?(developer|engineer)\b|\bteam lead(er)?\b.*\b(software|engineering|fullstack)\b|\b(mobile|fullstack|software|frontend|backend) (?:\w+ )?team lead(er)?\b/.test(s),
  "Product Manager": s => /\bproduct (?:owner and )?(managers?|management|lead)\b|\bmanager \| product\b/.test(s) && !/\b(production|marketing)\b/.test(s),
  "Architect": s => (/\b(project|junior|design|building|healthcare|residential|urban|conservation) architect|\barchitectural (designer|assistant|technologist)\b/.test(s) || /\barchitects?\b/.test(s)) && !/\b(software|solutions?|cloud|data|security|cybersecurity|cyber|enterprise|network|ai|genai|ml|system|systems|technical|application|infrastructure|platform|aws|azure|gcp|java|dotnet|devops|frontend|backend|fullstack|salesforce|sap|it|naval|landscape|information|integration|engineering|llm|agentic|database|hardware|chip|soc|business|product|servicenow|digital|automation)\b/.test(s),
  "Editor": s => /\beditors?\b/.test(s) && !/\b(video|film|photo|audio|sound|post production)\b/.test(s),
  "Producer": s => /\bproducers?\b/.test(s) && !/\b(music|insurance)\b/.test(s),
  "Research Scientist": s => /\b(research scientist|scientist|researcher|research fellow)s?\b/.test(s) && !/\b(data|decision|market|user|ux|design) (scientist|researcher)s?\b|\brecruiter\b/.test(s),
  "Research Assistant": s => /\bresearch (?:analyst and )?(assistant|associate)s?\b|\bresearch (analyst and associate|intern|internship)\b|\bjunior research fellow\b|\bstudentische hilfskraft\b|\bwissenschaftlicher? mitarbeiter/.test(s),
  "Research Engineer": s => /\b(research|rnd) (?:and development )?(?:software )?engineer\b/.test(s),
  "Postdoctoral Researcher": s => /\bpost ?doc\w*|\bresearch fellow\b/.test(s),
  "PhD Researcher": s => /\bphd\b|\bdoctoral (candidate|researcher|student)\b|\bdoktorand/.test(s) && !/\bpost ?doc/.test(s),
  "Teacher": s => /\bteachers?\b/.test(s) && !/\bteachers? (assistant|aide|trainer|recruit\w+)\b/.test(s),
  "Driver": s => /\bdrivers?\b/.test(s) && !/\b(software|device|developer|engineer|forklift)\b/.test(s),
  "Truck Driver": s => /\b(truck|cdl|hgv|lgv|lorry|trailer|frontend|frontend load|tanker) (?:\w+ ){0,3}drivers?\b|\bdriver\b.*\b(cdl|hgv)\b/.test(s) && !/\b(reach|forklift)\b/.test(s),
  "Heavy Equipment Operator": s => /\b(loader|skid steer|crane|excavator|bulldozer|heavy equipment|backhoe|stevedore)\b/.test(s) && !/\bengineer/.test(s),
  "Store Manager": s => /\b(store|shop|showroom|retail) (?:general )?manager\b|^(?:assistant |retail )*frontend manager\b/.test(s) && !/\b(app store|software)\b/.test(s),
  "Retail Supervisor": s => !/\bproduction\b/.test(s) && /\b(retail|store|floor) (?:frontend )?(supervisor|coordinator|team leader|shift lead)\b|\bfrontend (supervisor|coordinator|department|specialist(?! launch| \|))|\bfloor manager\b/.test(s) && !cat_soft(s),
  "Cashier": s => /\bcashiers?\b|\bcheckout operator\b/.test(s) && !/\bbank\b/.test(s),
  "Sales Associate": s => /\b(sales|retail|store|shop|salesfloor|frontend|merchandise and frontend) (?:and \w+ )?(associate|assistant)s?\b|\bsales ?(person|man|woman)\b|\bfrontend (?:team member|and customer service)\b/.test(s) && !/\b(manager|marketing|software)\b/.test(s),
  "Collections Officer": s => /\bcollections? (?:\w+ )?(officer|manager|executive|agent|specialist|associate)\b|\bdebt collector\b/.test(s) && !/\bwaste\b/.test(s),
  "Doctor": s => /\b(doctors?|physicians?|medical officer|general practitioner|hospitalist)\b/.test(s) && !/\b(assistant|recruiter|liaison)\b/.test(s),
  "Registered Nurse": s => /\b(nurses?|nursing officer|rn)\b/.test(s) && !/\bnurses? (manager|practitioner|educator|assistant|recruiter)\b|\b(head nurse|nursery|director)\b/.test(s),
  "Chartered Accountant": s => /\bchartered accountant|\bcertified public accountant\b|\bcpa\b|\bacca\b|\barticled (assistant|clerk)\b|(^|\| )ca( \||$| (article|articled|inter|qualified|finalist|fresher|trainee)\b)/.test(s),
  "Accountant": s => /\b(accountants?|accounts executive)\b|\baccounting (associate|intern|executive|specialist|trainee)\b|^accounting$/.test(s),
};

const cat_WORKSHOP = new Set(["Engineering", "Manufacturing and quality", "Real estate and construction", "Trades and logistics"]);
const cat_NOT = {
  "Sales Engineer": /\bsolutions? developer\b/, "HR Analyst": /\bengineer\b/, "Systems Engineer": /\bdesign system\b/, "Technical Lead": /\bdepartment\b/, "Design Engineer": /\b(chip|rtl|asic|vlsi|pcb|hardware|web|ux|ui|graphic)\b/,
  "Project Manager": /\bmanagement office\b/, "Warehouse Associate": /\bdata\b/, "Cleaner": /\bdata\b/, "Retail Buyer": /\bmedia\b/,
  "Lawyer": /\b(developer|patient|customer|client|brand|victim) advocate\b/, "Pilot": /\bpilot (plant|project|program)\b/,
  "Hardware Engineer": /\bsoftware\b/, "Electronics Engineer": /\bsoftware\b(?!.*\belectronic)/, "Power Electronics Engineer": /\bsoftware\b/,
};

/* ---------- the chosen role ---------- */
const cat_key = text => { const words = cat_strip(cat_title(text).parts.flat().filter(word => word !== "and")); return words.join(" "); };
const cat_CANON = new Map(), cat_SAID = new Map(), cat_PHRASES = new Map();
{ const add = (text, role, loose) => { for (const key of [cat_plain(text).trim(), "=" + cat_key(text)]) { if (key === "=engineer" || key[0] === "=" && /\b(intern|trainee)\b/.test(text)) continue; if (!cat_CANON.has(key)) cat_CANON.set(key, role); if (!loose && !cat_SAID.has(key)) cat_SAID.set(key, role); } };
  for (const role of cat_FIELD.keys()) add(role, role);
  for (const [role, words] of cat_ALSO) for (const word of words) add(word, role, cat_SEARCH_ONLY.has(role + "|" + word));
  for (const [word, role] of [["cloud and devops", "DevOps Engineer"], ["qa and testing", "QA Engineer"], ["data engineer", "Data Engineer"], ["embedded", "Embedded Software Engineer"]]) add(word, role);
  for (const [role, words] of cat_ALSO) cat_PHRASES.set(role, [role, ...words.filter(word => !cat_SEARCH_ONLY.has(role + "|" + word))].map(word => Object.assign(cat_title(word).parts.flat().filter((one, i, all) => all.length < 2 || !/^(senior|junior|graduate)$/.test(one)), { of: / of /.test(word) })).filter(words => words.length)); }
/** The role a posting or CV title names outright. */
const cat_exact = text => cat_SAID.get("=" + cat_key(text));
const cat_known = text => cat_FIELD.has(text) ? text : cat_CANON.get(cat_plain(text).trim()) ?? cat_CANON.get("=" + cat_key(text));

/** Does a posting with this title suit someone who chose this role? */
function roleMatches(role, jobTitle) {
  const title = cat_title(jobTitle), name = cat_known(role);
  if (!title.parts.length) return false;
  if (name) {
    if (cat_exact(jobTitle) === name) return true;
    const rule = cat_RULES[name];
    if (cat_NOT[name]?.test(title.s) || cat_WORKSHOP.has(cat_FIELD.get(name)) && /\bsoftware\b(?! testing)|\bfullstack\b|\bbackend leaning\b/.test(title.s) && name !== "Automation Engineer") return false;
    if (!rule) return cat_PHRASES.get(name).some(want => cat_phrase(want, title));
    const bossy = cat_FIELD.get(name) === "Software" || ["Data and AI", "Cloud and infrastructure", "Security"].includes(cat_FIELD.get(name));
    return !(bossy && cat_boss(title.s)) && rule(title.s);
  }
  const typed = cat_strip(cat_title(role).parts.flat().filter(word => word !== "and"));
  if (!typed.length) return false;
  if (cat_phrase(typed, title)) return true;
  const own = typed.filter(word => !cat_SKIP.has(word) && !cat_HEADS.has(word)), heads = typed.filter(word => cat_HEADS.has(word)), all = new Set(title.parts.flat());
  // Several words that say what kind of work: all of them, anywhere, with the same kind of job.
  return own.length > (heads.length ? 1 : 0) && typed.every(word => all.has(word) || !own.includes(word) && !heads.includes(word)) && !(cat_boss(title.s) && !heads.includes("manager"));
}

/* ---------- search ---------- */
const cat_letters = word => { let bits = 0; for (let i = 0; i < word.length; i++) bits |= 1 << word.charCodeAt(i) - 97; return bits; };
const cat_far = (a, b, most) => { let bits = a ^ b, n = 0; while (bits) { bits &= bits - 1; n++; } return n > most * 2; };
const cat_ROWS = [0, 1, 2].map(() => new Uint8Array(200));
/** Number of slips between two words, up to `most`. Swapped neighbours count as one. */
function cat_slips(a, b, most) {
  const wide = b.length; if (Math.abs(a.length - wide) > most) return most + 1;
  let [old, before, row] = cat_ROWS; for (let j = 0; j <= wide; j++) before[j] = j;
  for (let i = 1; i <= a.length; i++) {
    const from = Math.max(1, i - most), to = Math.min(wide, i + most); let best = row[from - 1] = from > 1 ? 99 : i;
    for (let j = from; j <= to; j++) {
      let cost = before[j - 1] + (a[i - 1] === b[j - 1] ? 0 : 1);
      if (row[j - 1] + 1 < cost) cost = row[j - 1] + 1;
      if (j < i + most && before[j] + 1 < cost) cost = before[j] + 1;
      if (i > 1 && j > 1 && a[i - 1] === b[j - 2] && a[i - 2] === b[j - 1] && old[j - 2] + 1 < cost) cost = old[j - 2] + 1;
      row[j] = cost; if (cost < best) best = cost;
    }
    if (best > most) return most + 1;
    [old, before, row] = [before, row, old];
  }
  return before[wide];
}
const cat_bits = text => cat_tidy(text).split(/[ |]+/).filter(word => word && word !== "and");
const cat_INDEX = [...cat_ALSO].flatMap(([role, words], order) => [role, ...words].map((text, i) => ({ role, order, main: i === 0, text: cat_plain(text), tidy: cat_bits(text).join(" "), words: cat_bits(text), stems: cat_bits(text).map(cat_stem) })));
const cat_VOCAB = [...new Set(cat_INDEX.flatMap(entry => entry.words))].filter(word => word.length > 2).map(word => [word, cat_letters(word)]), cat_JOINED = cat_INDEX.filter(entry => entry.main).map(entry => { const text = entry.text.replace(/ /g, ""); return [entry, text, cat_letters(text)]; });
const cat_COMMON = new Set("engineer developer manager executive analyst specialist officer assistant associate consultant designer coordinator technician job jobs work role".split(" "));
/** Up to 12 roles for what was typed, best first. */
function findRoles(query) {
  const raw = cat_plain(query).slice(0, 80).trim().replace(/\s+/g, " ").replace(/\s+(jobs?|roles?)$/, ""); if (!raw) return [];
  const words = cat_strip(cat_bits(raw)), tidy = words.join(" "), stems = words.map(cat_stem), key = stems.join(" "), best = new Map();
  const give = (entry, score) => { score -= entry.order / 1000; if (score > (best.get(entry.role) ?? 0)) best.set(entry.role, score); };
  if (!words.length) return [];
  for (const entry of cat_INDEX) {
    const side = entry.main ? 0 : 40;
    if (entry.text === raw) give(entry, 1000 - side);
    else if (entry.tidy === tidy || entry.stems.join(" ") === key) give(entry, 980 - side);
    else if (entry.text.startsWith(raw) || entry.tidy.startsWith(tidy)) give(entry, 860 - side * 2 - entry.words.length * 3);
    else {
      let whole = 0, hit = 0;
      words.forEach((word, i) => { if (entry.stems.includes(stems[i])) { whole++; hit++; } else if (word.length > 1 && entry.words.some(other => other.startsWith(word))) hit++; });
      if (hit === words.length) give(entry, 700 - side + whole * 5 - (entry.words.length - hit) * 6);
    }
  }
  if (best.size < 6 || Math.max(...best.values()) < 900 && raw.length > 4) {
    const near = words.map(word => { const most = word.length < 4 ? 0 : word.length < 8 ? 1 : 2, mask = cat_letters(word), found = new Map(); if (most) for (const [other, bits] of cat_VOCAB) { let least = cat_far(mask, bits, most) ? 9 : cat_slips(word, other, most); if (word.length > 4 && other.length > word.length + 1 && other[0] === word[0]) least = Math.min(least, cat_slips(word, other.slice(0, word.length), 1) + .5); if (least <= most) found.set(other, least); } return found; });
    if (raw.length > 5) { const joined = raw.replace(/ /g, ""), mask = cat_letters(joined); for (const [entry, text, bits] of cat_JOINED) { if (cat_far(mask, bits, 2)) continue; const slips = cat_slips(joined, text, 2); if (slips <= 2) give(entry, 470 - slips * 10); } }
    for (const entry of cat_INDEX) {
    let score = 0, hit = 0, told = false;
    words.forEach((word, i) => {
      if (entry.stems.includes(stems[i])) { hit++; score += 20; told ||= !cat_COMMON.has(stems[i]); return; }
      if (!near[i].size) return;
      let least = 9; for (const other of entry.words) least = Math.min(least, near[i].get(other) ?? 9);
      if (least < 9) { hit++; score += 16 - least * 4; told ||= !cat_COMMON.has(word); }
    });
    if (hit === words.length && score) give(entry, 480 + score - (entry.words.length - hit) * 8 - (entry.main ? 0 : 5));
    else if (told && hit >= Math.max(1, words.length / 2)) give(entry, 200 + score - (entry.words.length - hit) * 4);
   }
  }
  if (best.size < 12 && raw.length > 3) for (const field of ROLE_FIELDS) if (cat_plain(field.name).split(" ").some(word => word.length > 3 && word.startsWith(raw))) field.roles.forEach(role => { if (!best.has(role)) best.set(role, 100 - field.roles.indexOf(role)); });
  return [...best].sort((a, b) => b[1] - a[1]).slice(0, 12).map(([name]) => ({ name, field: cat_FIELD.get(name) }));
}

/* ---------- suggestions from a CV ---------- */
// "!" is enough alone; "~" is a tool of many jobs and only adds weight.
const cat_SKILLS = Object.entries({
  "Frontend Developer": "react!, next.js!, vue!, angular!, svelte!, typescript, javascript, html, css, tailwind, redux, sass, bootstrap, vite, webpack, jquery, ~git, ~figma",
  "Backend Developer": "node.js!, express, django!, flask, fastapi!, spring boot!, laravel, nestjs!, graphql, rest api, microservices, postgresql, mongodb, mysql, redis, kafka, go, java, ruby on rails, .net, rabbitmq, ~sql, ~docker, ~git, ~python",
  "Java Developer": "java!, spring boot!, spring, hibernate, maven, j2ee, junit, ~sql, ~microservices", "Python Developer": "python, django!, flask!, fastapi!, celery, sqlalchemy, ~sql, ~git", ".NET Developer": "c#!, .net!, asp.net!, entity framework, blazor, ~sql server", "PHP Developer": "php!, laravel!, symfony, codeigniter, ~mysql", "WordPress Developer": "wordpress!, elementor, woocommerce, shopify, webflow, ~php", "C++ Developer": "c++!, stl, qt, cmake, ~c", "Go Developer": "go, golang!, grpc, ~docker",
  "Android Developer": "android!, kotlin, jetpack compose, android studio, ~java", "iOS Developer": "swift!, swiftui!, ios!, xcode, objective-c", "Mobile App Developer": "react native!, flutter!, android, ios, expo, firebase, kotlin, swift", "Flutter Developer": "flutter!, dart!, ~firebase", "Salesforce Developer": "apex!, salesforce, lightning web components, soql, visualforce", "Game Developer": "unity!, unreal engine!, godot, ~c#, ~c++",
  "Data Analyst": "power bi!, tableau!, looker, data visualization, data analysis!, data cleaning, statistics, dax, google sheets, ~sql, ~excel, ~python, ~pandas, ~r", "Business Intelligence Analyst": "power bi, tableau, looker, dax, ssrs, ssis, data warehousing, qlik, ~sql, ~excel",
  "Data Scientist": "pandas, numpy, scikit-learn, statistics, r, matplotlib, jupyter, data science!, hypothesis testing, predictive modelling, machine learning, ~python, ~sql", "Machine Learning Engineer": "pytorch!, tensorflow!, keras, scikit-learn, machine learning!, deep learning!, mlflow, xgboost, neural networks, hugging face, ~python", "AI Engineer": "langchain!, llm!, llms!, rag!, openai, langgraph!, prompt engineering, vector database, ai agents!, hugging face, llamaindex, generative ai!, pinecone, ~python, ~fastapi", "Generative AI Engineer": "langchain, llm, llms, rag, langgraph, prompt engineering, vector database, ai agents, fine-tuning, generative ai, llamaindex", "Data Engineer": "airflow!, spark!, pyspark!, kafka, databricks!, snowflake!, etl!, hadoop, dbt!, bigquery, redshift, data pipelines!, ~sql, ~python", "Computer Vision Engineer": "opencv!, computer vision!, yolo!, image processing, ~pytorch", "NLP Engineer": "nlp!, spacy, nltk, transformers, bert, ~python", "MLOps Engineer": "mlflow, kubeflow!, mlops!, sagemaker, ~docker, ~kubernetes",
  "DevOps Engineer": "docker, kubernetes!, terraform!, jenkins!, ansible!, ci/cd!, helm, github actions, prometheus, grafana, argocd, ~aws, ~azure, ~gcp, ~linux", "Cloud Engineer": "aws!, azure!, gcp!, google cloud!, cloudformation, lambda, ec2, terraform, ~docker, ~kubernetes, ~linux", "Network Engineer": "ccna!, cisco, routing and switching!, bgp, ospf, vpn, lan, wan, tcp/ip, ~firewall", "System Administrator": "windows server!, active directory!, vmware, linux administration!, powershell, ~linux, ~bash", "Database Administrator": "oracle database, database administration!, performance tuning, sql server, backup and recovery, ~postgresql, ~mysql", "IT Support Engineer": "troubleshooting, desktop support!, ticketing, hardware support, active directory, printers, ~windows", "SAP Consultant": "sap abap!, sap fico!, sap mm!, sap sd!, sap hana!, ~sap",
  "Cybersecurity Analyst": "siem!, splunk, incident response!, vulnerability assessment!, network security, cybersecurity!, soc, wireshark, threat intelligence, nist, ~linux", "Penetration Tester": "penetration testing!, burp suite!, metasploit!, kali linux!, owasp, nmap, ethical hacking!",
  "Embedded Software Engineer": "embedded c!, rtos!, microcontrollers!, stm32!, arduino, firmware!, uart, i2c, spi, can bus, embedded systems!, autosar!, ~c, ~c++", "VLSI Design Engineer": "verilog!, vhdl!, systemverilog!, cadence, synopsys, rtl design!", "PCB Design Engineer": "altium!, kicad!, eagle, pcb design!", "Robotics Engineer": "ros!, robotics!, gazebo, ~python, ~c++", "IoT Engineer": "iot!, raspberry pi, mqtt, arduino, ~python",
  "QA Engineer": "manual testing!, test cases!, selenium!, jira, regression testing, bug tracking, postman, test plans, cypress!, playwright!, api testing!", "Automation Test Engineer": "selenium!, cypress!, playwright!, testng, cucumber, appium!, test automation!",
  "Graphic Designer": "photoshop!, illustrator!, indesign!, coreldraw!, typography, branding, canva, logo design!, adobe creative suite!", "UI/UX Designer": "figma!, wireframing!, prototyping, user research!, adobe xd!, sketch, usability testing, design systems, interaction design", "Motion Graphics Designer": "after effects!, motion graphics!, cinema 4d", "3D Artist": "blender!, 3ds max!, maya!, zbrush!, substance painter", "Interior Designer": "interior design!, space planning!, sketchup, 3ds max, ~autocad", "Fashion Designer": "fashion illustration!, garment construction!, pattern making!, draping, textiles",
  "Product Manager": "product management!, product roadmap!, roadmap!, user stories, product strategy!, prd, a/b testing, ~jira, ~user research", "Project Manager": "project management!, pmp!, ms project!, risk management, stakeholder management, budgeting, primavera, prince2!, ~jira", "Business Analyst": "business analysis!, requirements gathering!, requirement gathering!, brd!, uml, process mapping, user stories, gap analysis, ~jira, ~sql, ~excel", "Scrum Master": "scrum!, sprint planning, csm, kanban, ~agile, ~jira",
  "Digital Marketing Executive": "digital marketing!, google analytics, seo, sem, google ads, facebook ads, meta ads, email marketing, social media marketing, content marketing", "SEO Specialist": "seo!, keyword research!, link building!, ahrefs!, semrush!, on-page seo, google search console", "Performance Marketing Manager": "google ads!, meta ads!, facebook ads!, ppc!, performance marketing!, media buying, roas", "Social Media Manager": "social media marketing!, social media management!, instagram, content calendar, hootsuite, community management", "Marketing Manager": "marketing strategy!, brand management, campaign management!, market research, go-to-market", "Market Research Analyst": "market research!, survey design, spss, focus groups",
  "Content Writer": "content writing!, copywriting, blogging, proofreading, creative writing, editing, ~seo", "Video Editor": "video editing!, premiere pro!, adobe premiere pro!, final cut pro!, davinci resolve!, after effects", "Photographer": "photography!, lightroom!, photo editing", "Technical Writer": "technical writing!, api documentation, madcap flare, dita", "Journalist": "journalism!, reporting, news writing!, interviewing, fact checking", "Translator": "translation!, interpretation, localization, subtitling",
  "Sales Executive": "sales!, cold calling, lead generation, negotiation, crm, b2b sales, field sales, closing, prospecting, ~salesforce", "Business Development Executive": "business development!, lead generation, b2b sales!, cold emailing, prospecting, ~negotiation, ~crm", "Account Manager": "account management!, key account management!, client relationship management, upselling",
  "Customer Service Representative": "customer service!, customer support!, call handling!, complaint resolution, zendesk, freshdesk, live chat", "Customer Success Manager": "customer success!, onboarding, churn, gainsight, renewals",
  "Accountant": "tally!, tally erp!, tally prime!, bookkeeping!, gst!, general ledger!, accounting!, accounts payable, accounts receivable, bank reconciliation!, tds, financial statements, quickbooks!, balance sheet, journal entries, ~sap, ~excel", "Tax Consultant": "gst, income tax!, taxation!, tds, tax returns!, vat", "Auditor": "auditing!, internal audit!, statutory audit!, internal controls, ifrs, audit", "Financial Analyst": "financial modelling!, financial modeling!, valuation!, forecasting, budgeting, variance analysis!, financial analysis!, dcf, bloomberg, ~excel", "Accounts Payable Specialist": "accounts payable!, invoice processing!, vendor reconciliation", "Payroll Specialist": "payroll!, payroll processing!, pf, esi",
  "Relationship Manager": "relationship management!, retail banking!, casa, cross-selling, wealth management", "KYC Analyst": "kyc!, aml!, customer due diligence!, transaction monitoring", "Credit Analyst": "credit analysis!, credit risk!, loan underwriting, cibil", "Actuary": "actuarial science!, actuarial modelling!, reserving, pricing models",
  "HR Executive": "hr operations!, employee engagement, onboarding, hrms, payroll, employee relations, attendance management, human resources!", "Recruiter": "recruitment!, talent acquisition!, sourcing, screening, naukri, linkedin recruiter!, interview scheduling",
  "Supply Chain Analyst": "supply chain!, supply chain management!, demand planning, inventory management, logistics, sap mm, ~excel", "Procurement Specialist": "procurement!, vendor management, purchasing!, negotiation, rfq, strategic sourcing", "Logistics Coordinator": "logistics!, freight, shipping, dispatch, customs clearance!, transportation", "Data Entry Operator": "data entry!, typing!, typing speed, ~excel, ~ms word", "Administrative Assistant": "office administration!, calendar management!, filing, travel arrangements, minutes of meeting, ~ms office", "Operations Manager": "operations management!, process improvement, team management, p&l, kpi",
  "Mechanical Engineer": "solidworks!, catia!, ansys, thermodynamics, creo!, gd&t!, mechanical design!, fusion 360, ~autocad", "Civil Engineer": "staad pro!, staad.pro!, etabs!, revit, surveying, concrete, bar bending schedule!, civil 3d!, quantity surveying, site supervision, ~autocad", "Electrical Engineer": "etap!, power systems!, transformers, switchgear!, electrical design!, substation, matlab, ~autocad", "Automation Engineer": "plc!, scada!, hmi, ladder logic!, siemens tia portal!", "Design Engineer": "solidworks, catia, creo, gd&t, nx, product design, ~autocad", "CAE Engineer": "ansys!, fea!, cfd!, hypermesh!, abaqus!", "HVAC Engineer": "hvac!, duct design, heat load calculation!",
  "Quality Engineer": "six sigma, iso 9001!, 7 qc tools!, spc!, fmea!, ppap!, quality control, root cause analysis", "Production Engineer": "lean manufacturing!, production planning!, kaizen, 5s, ~quality control", "Safety Officer": "nebosh!, hazard identification!, osha!, iosh!, risk assessment, fire safety",
  "Registered Nurse": "patient care!, nursing!, iv therapy!, iv cannulation!, medication administration!, wound care!, vital signs!, triage, bls, acls, patient assessment, infection control, cpr, phlebotomy", "ICU Nurse": "ventilator management!, ventilator care!, icu!, critical care!, acls", "Doctor": "clinical diagnosis!, mbbs!, surgery, patient examination!, general medicine!", "Pharmacist": "dispensing!, pharmacology!, prescription review!, drug interactions, gpat, pharmacy!", "Physiotherapist": "physiotherapy!, manual therapy!, exercise therapy!, rehabilitation, electrotherapy!", "Medical Coder": "icd-10!, cpt!, medical coding!, hcpcs!, medical billing!", "Lab Technician": "haematology!, hematology!, pathology, sample collection, clinical biochemistry!, blood banking",
  "Chemist": "hplc!, titration!, gas chromatography!, organic synthesis!, spectroscopy, nmr, glp", "Biotechnologist": "pcr!, cell culture!, western blot!, elisa!, crispr!, gel electrophoresis", "Microbiologist": "microbiology!, sterility testing!, gram staining!, bioburden", "Clinical Research Associate": "clinical trials!, ich-gcp!, gcp guidelines, informed consent, edc, clinical research!", "Bioinformatics Scientist": "bioinformatics!, genomics!, rna-seq!, biopython, ~r, ~python",
  "Teacher": "teaching!, lesson planning!, classroom management!, curriculum development, b.ed!, ctet!, student assessment", "Instructional Designer": "instructional design!, articulate storyline!, addie!, e-learning, lms",
  "Lawyer": "litigation!, legal research, drafting pleadings!, court appearances!, civil law, criminal law", "Legal Associate": "legal research!, legal drafting!, contract drafting!, due diligence, corporate law, contract review", "Patent Analyst": "patent search!, patent drafting!, prior art!, intellectual property",
  "Social Worker": "case management!, social work!, counselling, crisis intervention!, safeguarding, community outreach", "Monitoring and Evaluation Officer": "monitoring and evaluation!, kobo toolbox!, logframe!, baseline surveys", "Fundraising Manager": "fundraising!, donor management!, grant writing!",
  "Chef": "menu planning!, food preparation, culinary!, culinary arts!, haccp, kitchen management!, continental cuisine!, indian cuisine!, tandoor, garde manger!, food safety, cooking, food costing", "Pastry Chef": "baking!, pastry!, cake decoration!, bakery, chocolate work", "Waiter": "table service!, food and beverage service!, pos, wine service, order taking", "Barista": "latte art!, espresso!, coffee brewing!", "Bartender": "mixology!, cocktails!, bar management", "Receptionist": "front desk!, front office!, reception!, opera pms, guest relations, telephone etiquette", "Travel Consultant": "amadeus!, galileo!, itinerary planning!, ticketing, visa processing",
  "Sales Associate": "retail sales!, visual merchandising, stock replenishment, pos, upselling, ~customer service", "Cashier": "cash handling!, billing, pos", "Ecommerce Executive": "amazon seller central!, product listing!, flipkart seller!, shopify, catalogue management",
  "Electrician": "electrical wiring!, wiring!, house wiring!, conduit, electrical maintenance", "Welder": "arc welding!, tig welding!, mig welding!, gas cutting, fabrication", "CNC Machinist": "cnc!, lathe!, milling, g-code!, fanuc", "Mechanic": "engine repair!, vehicle maintenance!, automobile repair!, brake repair", "Truck Driver": "hgv licence!, cdl!, heavy vehicle driving!, heavy vehicle licence!", "Driver": "driving licence, defensive driving!, route planning", "Warehouse Associate": "order picking!, picking and packing!, forklift, wms, inventory control",
  "Architect": "architectural design!, revit, sketchup, building regulations, space planning, lumion, rhino, ~autocad", "BIM Modeler": "bim!, navisworks!, revit", "Real Estate Agent": "property sales!, real estate!, site visits, property valuation", "Quantity Surveyor": "quantity surveying!, boq!, bill of quantities!, cost estimation, rate analysis",
}).flatMap(([role, words], order) => cat_FIELD.has(role) ? [{ role, order, skills: new Map(words.split(", ").map(word => [cat_skill(word.replace(/^~|!$/g, "")), word[0] === "~" ? .4 : word.endsWith("!") ? 2 : 1])) }] : []);
function cat_skill(text) { return cat_plain(text).replace(/\(.*?\)/g, " ").replace(/\b(react|vue|node|next|nest|express|angular)[. ]?js\b/g, "$1").replace(/[\s_-]+/g, " ").replace(/^(ms|microsoft|advanced|basic|adobe|apache|google cloud platform)\s(?=\S)/, "").trim().replace(/^google cloud platform$/, "gcp").replace(/^amazon web services$/, "aws").replace(/^(scikit learn|sklearn)$/, "scikit learn").replace(/^retrieval augmented generation$/, "rag").replace(/^large language models?$/, "llm").replace(/^tailwind css$/, "tailwind").replace(/^css3$/, "css").replace(/^html5$/, "html").replace(/^restful? apis?$/, "rest api").replace(/^postgres$/, "postgresql").replace(/^golang$/, "go").replace(/^tally (erp ?9?|prime)$/, "tally"); }
const cat_TECH = new Set(["Software", "Data and AI", "Cloud and infrastructure", "Security", "Hardware and electronics", "Software testing"]);
const cat_list = words => words.length < 2 ? words.join("") : words.slice(0, -1).join(", ") + " and " + words.at(-1);
const cat_seen = new Map();
/** A title that only names a field ("Marketing Intern") points to the jobs people start with there. */
const cat_FIRST = [
  [/^marketing$/, ["Marketing Executive", "Digital Marketing Executive", "Marketing Analyst"]],
  [/^(hr|human resources?|people)$/, ["HR Executive", "HR Generalist", "Recruiter"]],
  [/^sales$/, ["Sales Executive", "Sales Representative"]],
  [/^(finance|financial)$/, ["Financial Analyst", "Accountant"]],
  [/^(accounts?|accounting)$/, ["Accounts Assistant", "Accountant"]],
  [/^design$/, ["Graphic Designer", "UI/UX Designer"]],
  [/^operations?$/, ["Operations Executive"]],
  [/^(supply chain|logistics)$/, ["Supply Chain Analyst", "Logistics Coordinator"]],
  [/^(software|it|tech|technology|programming|development)$/, ["Software Engineer"]],
  [/^data$/, ["Data Analyst"]],
];
/** The roles one title names, closest first. */
function cat_named(title) {
  const clean = String(title ?? "").split(/\s+(?:at|@)\s+|\n/)[0].trim(); if (!clean || clean.length > 120) return [];
  if (cat_seen.has(clean)) return cat_seen.get(clean);
  const known = cat_exact(clean), found = known ? [known] : [], own = new Set(cat_title(clean).parts.flat());
  const others = [...cat_FIELD.keys()].filter(role => role !== known && roleMatches(role, clean)).map((role, i) => [role, Math.max(...cat_PHRASES.get(role).map(want => want.filter(word => own.has(word)).length / Math.max(want.length, 1) + (want.every(word => own.has(word)) ? want.length : 0))) - i / 5000]).sort((a, b) => b[1] - a[1]);
  const near = found.length || others.length ? [] : (cat_FIRST.find(([words]) => words.test(clean.toLowerCase().replace(/\b(summer|winter|spring|autumn|fall|part time|full time|graduate|management|student|intern(ship)?|trainee|apprentice|praktikant(in)?|praktikum|stagiaire|assistant|associate|team|department|dept|in|and|the)\b|[^\p{L}/]+/gu, " ").trim().replace(/\s+/g, " "))) || [, []])[1];
  const all = [...found, ...others.map(([role]) => role), ...near].slice(0, 3); if (cat_seen.size > 500) cat_seen.clear(); cat_seen.set(clean, all); return all;
}
/** Up to 6 roles a CV points to, each with the words that point to it. */
function suggestRoles({ titles = [], skills = [], headline = "" } = {}) {
  const out = new Map(), put = (name, why, score) => { const old = out.get(name); if (!old || old.score < score) out.set(name, { name, why, score }); };
  const said = (Array.isArray(titles) ? titles : [titles]).filter(title => title && typeof title === "string"), fields = new Set();
  // "Clinical Data Coordinator" is filed under Clinical Data Manager, but it is not that rank: the person's own title is offered.
  const rank = text => /\b(manager|director|head|lead|coordinator|associate|assistant|officer|executive|supervisor)\b/i.exec(text)?.[1].toLowerCase() ?? "";
  const mine = (title, name) => { const own = String(title).split(/\s+(?:at|@)\s+|\n/)[0].trim().replace(/\s+/g, " "); return cat_exact(own) === name && rank(own) && rank(own) !== rank(name) ? own : name; };
  said.forEach((title, i) => cat_named(title).forEach((name, j) => { fields.add(cat_FIELD.get(name)); put(mine(title, name), `${title.split(/\s+(?:at|@)\s+|\n/)[0].trim().replace(/\s+/g, " ")} in your work history`, 100 - i * 4 - j * 12); }));
  for (const part of String(headline ?? "").split(/[|•·,;\n]| - | – /)) cat_named(part).slice(0, 2).forEach((name, j) => { fields.add(cat_FIELD.get(name)); put(mine(part.trim(), name), `${part.trim().replace(/\s+/g, " ")} in your headline`, 90 - j * 12); });
  const have = new Map(); for (const skill of Array.isArray(skills) ? skills : String(skills).split(",")) if (typeof skill === "string" && skill.trim() && !have.has(cat_skill(skill))) have.set(cat_skill(skill), skill.trim());
  const techy = [...fields].some(field => cat_TECH.has(field)), settled = fields.size > 0;
  const rows = cat_SKILLS.map(({ role, order, skills: want }) => { const hits = [...have].filter(([key]) => want.has(key)).sort((a, b) => want.get(b[0]) - want.get(a[0])); return { role, order, hits: hits.map(hit => hit[1]), weight: hits.reduce((sum, [key]) => sum + want.get(key), 0), solid: hits.filter(([key]) => want.get(key) >= 1).length }; });
  const front = rows.find(row => row.role === "Frontend Developer"), back = rows.find(row => row.role === "Backend Developer");
  if (front.solid > 1 && back.solid > 1) rows.push({ role: "Full Stack Developer", order: 0, hits: [...front.hits.slice(0, 2), ...back.hits.filter(hit => !front.hits.includes(hit)).slice(0, 2)], weight: Math.min(front.weight, back.weight) + 3, solid: 4 });
  for (const { role, order, hits, weight, solid } of rows) {
    if (weight < 2 || !solid) continue;
    const field = cat_FIELD.get(role), tech = cat_TECH.has(field), near = fields.has(field);
    if (settled && !near && (tech !== techy ? solid < 5 : solid < 2)) continue;
    const why = `${cat_list(hits.slice(0, 3))} in your CV`, old = out.get(role);
    put(role, why, Math.min(86, 30 + weight * 5 + (near ? 8 : 0)) - order / 1000);
    if (old) out.get(role).score += Math.min(9, weight);
  }
  return [...out.values()].sort((a, b) => b.score - a.score).slice(0, 6).map(({ name, why }) => ({ name, why }));
}
