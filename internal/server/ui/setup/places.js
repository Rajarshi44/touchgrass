"use strict";
/* Countries and cities: the lists, search, and reading a place out of a line of text.
   Name | code | money | other names | cities, biggest job places first. "+" before a name: written with "the".
   A city's other names follow "=". Names spelled the way the postings spell them. */
const pl_TEXT = `
Afghanistan|AF|AFN||Kabul,Herat,Kandahar,Mazar-i-Sharif,Jalalabad
Albania|AL|ALL|Shqiperia|Tirana=Tirane,Durrës,Vlorë,Shkodër,Elbasan
Algeria|DZ|DZD|Algerie|Algiers=Alger,Oran,Constantine,Annaba,Blida,Sétif
Andorra|AD|EUR||Andorra la Vella,Escaldes-Engordany,Encamp
Angola|AO|AOA||Luanda,Huambo,Lobito,Benguela,Lubango
Antigua and Barbuda|AG|XCD|Antigua|St. John's,All Saints,Liberta
Argentina|AR|ARS||Buenos Aires=CABA=Capital Federal,Córdoba,Rosario,Mendoza,La Plata,San Miguel de Tucumán=Tucuman,Mar del Plata,Salta,Santa Fe,San Juan,Neuquén,Bahía Blanca,Resistencia,Posadas
Armenia|AM|AMD||Yerevan=Erevan,Gyumri,Vanadzor,Dilijan
Australia|AU|AUD||Sydney=悉尼,Melbourne=Melborne,Brisbane,Perth,Adelaide,Canberra,Gold Coast,Newcastle,Hobart,Darwin,Geelong,Wollongong,Sunshine Coast,Townsville,Cairns,Toowoomba,Ballarat,Bendigo,Launceston,Mackay,Rockhampton,Parramatta,North Sydney,Macquarie Park,Albury,Bunbury,Wagga Wagga,Mildura,Shepparton,Port Macquarie,Tamworth,Orange,Dubbo,Gladstone,Kalgoorlie,Alice Springs
Austria|AT|EUR|Osterreich|Vienna=Wien,Graz,Linz,Salzburg,Innsbruck,Klagenfurt,Villach,Wels,St. Pölten,Dornbirn,Steyr,Leoben,Friesach
Azerbaijan|AZ|AZN||Baku=Baki,Ganja,Sumqayit=Sumgait,Lankaran
+Bahamas|BS|BSD|The Bahamas|Nassau,Freeport,Marsh Harbour
Bahrain|BH|BHD||Manama,Muharraq,Riffa,Hamad Town,Isa Town
Bangladesh|BD|BDT||Dhaka=Dacca,Chattogram=Chittagong,Khulna,Rajshahi,Sylhet,Gazipur,Narayanganj,Cumilla=Comilla,Rangpur,Mymensingh,Barishal=Barisal,Bogura=Bogra,Savar,Jashore=Jessore,Cox's Bazar
Barbados|BB|BBD||Bridgetown,Speightstown,Oistins
Belarus|BY|BYN|Byelorussia|Minsk,Gomel=Homyel,Brest,Grodno=Hrodna,Vitebsk,Mogilev
Belgium|BE|EUR|Belgie,Belgique|Brussels=Bruxelles=Brussel,Antwerp=Antwerpen,Ghent=Gent=Gand,Leuven=Louvain,Liège,Charleroi,Bruges=Brugge,Mechelen=Malines,Hasselt,Namur,Mons,Kortrijk,Genk,Louvain-la-Neuve,Zaventem,Diegem,Aalst,Ostend=Oostende,Wavre,Groot-Bijgaarden
Belize|BZ|BZD||Belize City,Belmopan,San Ignacio,San Pedro
Benin|BJ|XOF|Dahomey|Cotonou,Porto-Novo,Parakou,Abomey-Calavi
Bermuda|BM|BMD||Hamilton,St. George's
Bhutan|BT|BTN||Thimphu,Phuntsholing,Paro,Gelephu
Bolivia|BO|BOB||Santa Cruz de la Sierra=Santa Cruz,La Paz,Cochabamba,El Alto,Sucre,Oruro
Bosnia and Herzegovina|BA|BAM|Bosnia,BiH|Sarajevo,Banja Luka,Mostar,Tuzla,Zenica
Botswana|BW|BWP||Gaborone,Francistown,Maun,Palapye
Brazil|BR|BRL|Brasil|São Paulo=Sampa,Rio de Janeiro=Rio,Belo Horizonte,Brasília,Curitiba,Porto Alegre,Recife,Florianópolis,Campinas,Salvador,Fortaleza,Goiânia,Joinville,São José dos Campos,Blumenau,Manaus,Ribeirão Preto,Barueri,Osasco,Santos,Sorocaba,Uberlândia,Londrina,Maringá,Vitória,Natal,Belém,Guarulhos
Brunei|BN|BND|Brunei Darussalam|Bandar Seri Begawan,Kuala Belait,Seria,Tutong
Bulgaria|BG|EUR||Sofia=Sofiya,Plovdiv,Varna,Burgas,Ruse,Stara Zagora,Veliko Tarnovo
Burkina Faso|BF|XOF|Upper Volta|Ouagadougou,Bobo-Dioulasso,Koudougou
Burundi|BI|BIF||Bujumbura,Gitega,Ngozi
Cambodia|KH|KHR|Kampuchea|Phnom Penh,Siem Reap,Sihanoukville,Battambang
Cameroon|CM|XAF|Cameroun|Douala,Yaoundé,Bafoussam,Bamenda,Garoua,Buea
Canada|CA|CAD||Toronto=GTA,Montréal=Montreal,Vancouver,Calgary,Ottawa,Edmonton,Waterloo,Mississauga,Winnipeg,Québec City=Quebec City=Ville de Québec,Hamilton,Halifax,Kitchener,London,Brampton,Markham,Burnaby,Victoria,Richmond Hill,Vaughan,Surrey,Richmond,Saskatoon,Regina,Laval,Oakville,Burlington,Windsor,Kingston,Guelph,Fredericton,Moncton,Saint John,St. John's,Charlottetown,Kelowna,Gatineau,Sherbrooke,Barrie,Sudbury,Thunder Bay,Red Deer,Lethbridge,Summerside,Stellarton,New Minas
Cape Verde|CV|CVE|Cabo Verde|Praia,Mindelo,Espargos
+Cayman Islands|KY|KYD|Caymans|George Town,West Bay,Bodden Town
+Central African Republic|CF|XAF||Bangui,Bimbo,Berbérati
Chad|TD|XAF|Tchad|N'Djamena,Moundou,Sarh
Chile|CL|CLP||Santiago=Santiago de Chile,Valparaíso,Concepción,Viña del Mar,Antofagasta,Temuco,La Serena,Rancagua,Puerto Montt,Iquique,Talca
China|CN|CNY|PRC,Mainland China,Peoples Republic of China,中国|Shanghai=上海,Beijing=Peking=北京,Shenzhen=深圳,Guangzhou=Canton=广州,Hangzhou=杭州,Suzhou,Chengdu,Nanjing=Nanking,Wuhan,Tianjin=Tientsin,Xi'an=Xian,Chongqing=Chungking,Dalian,Xiamen=Amoy,Qingdao=Tsingtao,Wuxi,Ningbo,Dongguan,Foshan,Hefei,Changsha,Zhuhai,Jinan,Zhengzhou,Shenyang,Kunming,Fuzhou,Harbin,Changzhou,Kunshan
Colombia|CO|COP||Bogotá,Medellín,Cali,Barranquilla,Bucaramanga,Cartagena,Pereira,Manizales,Cúcuta,Ibagué,Santa Marta
+Comoros|KM|KMF||Moroni,Mutsamudu,Fomboni
Costa Rica|CR|CRC||San José=San Jose,Heredia,Alajuela,Cartago,Escazú,Liberia,Limón
Croatia|HR|EUR|Hrvatska|Zagreb,Split,Rijeka,Osijek,Zadar,Varaždin,Pula,Dubrovnik
Cuba|CU|CUP||Havana=La Habana,Santiago de Cuba,Camagüey,Holguín,Santa Clara
Cyprus|CY|EUR|Kypros|Limassol=Lemesos,Nicosia=Lefkosia,Larnaca=Larnaka,Paphos,Famagusta
Czechia|CZ|CZK|Czech Republic,Cesko|Prague=Praha,Brno,Ostrava,Plzeň=Pilsen,Olomouc,Liberec,České Budějovice,Hradec Králové,Pardubice,Zlín,Mladá Boleslav
+Democratic Republic of the Congo|CD|CDF|DRC,DR Congo,Congo Kinshasa,Zaire,Democratic Republic of Congo|Kinshasa,Lubumbashi,Goma,Mbuji-Mayi,Kisangani,Bukavu
Denmark|DK|DKK|Danmark|Copenhagen=København=Kobenhavn=Copenhague,Aarhus=Århus,Odense,Aalborg=Ålborg,Esbjerg,Kolding,Vejle,Horsens,Kgs. Lyngby=Kongens Lyngby=Lyngby,Billund,Roskilde,Herning,Ballerup,Randers,Sønderborg
Djibouti|DJ|DJF||Djibouti City=Djibouti,Ali Sabieh,Tadjoura
Dominica|DM|XCD||Roseau,Portsmouth,Marigot
+Dominican Republic|DO|DOP|Republica Dominicana|Santo Domingo,Santiago de los Caballeros=Santiago,Punta Cana,La Romana,San Cristóbal,Puerto Plata
Ecuador|EC|USD||Quito,Guayaquil,Cuenca,Manta,Ambato,Loja
Egypt|EG|EGP|Misr|Cairo=Al Qahirah,Alexandria,Giza,New Cairo,6th of October City=6th of October,Port Said,Suez,Mansoura,Tanta,Ismailia,Assiut,Luxor,Aswan,Hurghada,Sharm El Sheikh
El Salvador|SV|USD||San Salvador,Santa Tecla,Santa Ana,San Miguel
Equatorial Guinea|GQ|XAF||Malabo,Bata,Ebebiyín
Eritrea|ER|ERN||Asmara,Keren,Massawa
Estonia|EE|EUR|Eesti|Tallinn,Tartu,Narva,Pärnu,Viljandi
Eswatini|SZ|SZL|Swaziland|Mbabane,Manzini,Matsapha
Ethiopia|ET|ETB||Addis Ababa,Dire Dawa,Mekelle,Adama,Hawassa,Bahir Dar,Gondar
+Faroe Islands|FO|DKK|Faroes|Tórshavn,Klaksvík,Runavík
Fiji|FJ|FJD||Suva,Nadi,Lautoka,Labasa
Finland|FI|EUR|Suomi|Helsinki=Helsingfors,Espoo,Tampere,Oulu,Turku,Vantaa,Jyväskylä,Lahti,Kuopio,Lappeenranta,Vaasa,Joensuu
France|FR|EUR||Paris,Lyon=Lyons,Toulouse,Nantes,Bordeaux,Lille,Marseille=Marseilles,Nice,Grenoble,Strasbourg=Strassburg,Rennes,Montpellier,Sophia Antipolis,Aix-en-Provence,La Défense,Boulogne-Billancourt,Courbevoie,Issy-les-Moulineaux,Rouen,Reims,Tours,Clermont-Ferrand,Dijon,Angers,Metz,Nancy,Orléans,Caen,Brest,Le Havre,Saint-Étienne,Annecy,Le Mans,Mulhouse,Pau,Versailles,Saclay
Gabon|GA|XAF||Libreville,Port-Gentil,Franceville
+Gambia|GM|GMD|The Gambia|Banjul,Serekunda,Brikama
Georgia|GE|GEL|Sakartvelo|Tbilisi,Batumi,Kutaisi,Rustavi,Zugdidi
Germany|DE|EUR|Deutschland,Allemagne|Berlin,Munich=München=Muenchen,Hamburg,Frankfurt=Frankfurt am Main,Cologne=Köln=Koeln,Stuttgart,Düsseldorf=Duesseldorf,Leipzig,Dresden,Hannover=Hanover,Nuremberg=Nürnberg=Nuernberg,Karlsruhe,Bonn,Dortmund,Essen,Bremen,Mannheim,Erlangen,Heidelberg,Walldorf,Darmstadt,Aachen,Münster,Wolfsburg,Ingolstadt,Regensburg,Augsburg,Freiburg=Freiburg im Breisgau,Braunschweig=Brunswick,Bielefeld,Jena,Potsdam,Kiel,Mainz,Wiesbaden,Ulm,Würzburg,Magdeburg,Erfurt,Chemnitz,Rostock,Saarbrücken,Kassel,Duisburg,Bochum,Wuppertal,Lübeck,Paderborn,Kaiserslautern,Friedrichshafen,Reutlingen,Gerlingen,Renningen,Neckarsulm,Hilden,Grünwald b. München=Grünwald
Ghana|GH|GHS||Accra,Kumasi,Tema,Takoradi,Tamale,Cape Coast
Gibraltar|GI|GIP||Gibraltar
Greece|GR|EUR|Hellas,Ellada|Athens=Athina,Thessaloniki=Salonica,Patras=Patra,Heraklion=Iraklio,Larissa,Volos,Ioannina,Chania,Piraeus,Marousi,Paiania
Greenland|GL|DKK||Nuuk,Sisimiut,Ilulissat
Grenada|GD|XCD||St. George's,Gouyave,Grenville
Guatemala|GT|GTQ||Guatemala City=Ciudad de Guatemala,Quetzaltenango,Antigua Guatemala,Mixco,Escuintla
Guernsey|GG|GBP||St. Peter Port,St. Sampson
Guinea|GN|GNF|Guinea Conakry|Conakry,Kankan,Nzérékoré
Guinea-Bissau|GW|XOF||Bissau,Bafatá,Gabú
Guyana|GY|GYD||Georgetown,Linden,New Amsterdam
Haiti|HT|HTG||Port-au-Prince,Cap-Haïtien,Les Cayes,Pétion-Ville
Honduras|HN|HNL||Tegucigalpa,San Pedro Sula,La Ceiba,Choloma
Hong Kong SAR China|HK|HKD|Hong Kong,HKSAR,Hongkong,香港|Hong Kong=Hongkong,Central,Kowloon,Quarry Bay,Wan Chai,Tsim Sha Tsui,Kwun Tong,Causeway Bay,Sha Tin=Shatin,Tsuen Wan,Admiralty,Mong Kok
Hungary|HU|HUF|Magyarorszag|Budapest,Debrecen,Szeged,Győr,Pécs,Miskolc,Kecskemét,Székesfehérvár,Veszprém,Hatvan,Maklár
Iceland|IS|ISK||Reykjavík,Kópavogur,Hafnarfjörður,Akureyri
India|IN|INR|Bharat,Hindustan|Bengaluru=Bangalore=Banglore=Bengalore=Blr=Hosur Road Bangalore,Hyderabad=Secunderabad=Hyd=Cyberabad,Pune=Poona=Pimpri-Chinchwad=Pimpri,Mumbai=Bombay,Gurugram=Gurgaon,Chennai=Madras,New Delhi=Delhi=Delhi NCR=NCR,Noida=New Okhla,Kolkata=Calcutta,Ahmedabad=Amdavad,Navi Mumbai=New Bombay,Thane,Jaipur,Kochi=Cochin=Ernakulam=Kakkanad,Coimbatore=Kovai,Thiruvananthapuram=Trivandrum,Chandigarh,Indore,Nagpur,Lucknow,Ghaziabad,Faridabad,Greater Noida,Vadodara=Baroda,Surat,Bhubaneswar=Bhubaneshwar,Visakhapatnam=Vizag=Vishakhapatnam,Mysuru=Mysore,Mohali=Sahibzada Ajit Singh Nagar=SAS Nagar,Bhopal,Patna,Mangaluru=Mangalore,Nashik=Nasik,Vijayawada=Bezawada,Madurai,Guwahati=Gauhati,Ludhiana,Raipur,Ranchi,Dehradun=Dehra Dun,Gandhinagar=GIFT City,Kanpur=Cawnpore,Rajkot,Tiruchirappalli=Trichy=Tiruchi=Trichinopoly,Agra,Varanasi=Banaras=Benares=Kashi,Prayagraj=Allahabad,Amritsar,Jalandhar=Jullundur,Panchkula,Hubballi=Hubli,Dharwad,Belagavi=Belgaum,Kalaburagi=Gulbarga,Siliguri,Durgapur,Asansol,Howrah=Haora,Kharagpur,Jamshedpur=Tatanagar,Dhanbad,Bokaro,Rourkela,Cuttack,Panaji=Panjim=Goa,Margao=Madgaon,Vasco da Gama,Kozhikode=Calicut,Thrissur=Trichur,Kannur=Cannanore,Kollam=Quilon,Palakkad=Palghat,Kottayam,Alappuzha=Alleppey,Salem,Erode,Tiruppur=Tirupur,Vellore,Hosur,Tirunelveli,Thanjavur=Tanjore,Puducherry=Pondicherry=Pondy,Sriperumbudur,Warangal,Karimnagar,Nizamabad,Guntur,Tirupati,Nellore,Kurnool,Rajahmundry=Rajamahendravaram,Kakinada,Anantapur,Aurangabad=Chhatrapati Sambhajinagar=Sambhajinagar,Kolhapur,Solapur=Sholapur,Sangli,Satara,Amravati,Ahmednagar=Ahilyanagar,Jalgaon,Nanded,Udaipur,Jodhpur,Kota,Ajmer,Bikaner,Alwar,Bhiwadi,Neemrana,Bhavnagar,Jamnagar,Anand,Vapi,Ankleshwar,Bharuch,Gwalior,Jabalpur,Ujjain,Bilaspur,Bhilai,Durg,Gorakhpur,Meerut,Bareilly,Aligarh,Moradabad,Jhansi,Mathura,Sonipat=Sonepat,Panipat,Karnal,Rohtak,Hisar=Hissar,Ambala,Manesar,Patiala,Bathinda=Bhatinda,Haridwar=Hardwar,Roorkee,Rudrapur,Haldwani,Shimla=Simla,Solan,Baddi,Jammu,Srinagar,Gaya,Muzaffarpur,Bhagalpur,Shillong,Agartala,Imphal,Aizawl,Dimapur,Kohima,Itanagar,Gangtok,Dibrugarh,Jorhat,Silchar,Tumakuru=Tumkur,Davanagere=Davangere,Shivamogga=Shimoga,Udupi,Manipal,Port Blair=Sri Vijaya Puram
Indonesia|ID|IDR||Jakarta=Djakarta,Surabaya,Bandung,Tangerang,Bekasi,Medan,Yogyakarta=Jogja=Jogjakarta,Semarang,Denpasar=Bali,Batam,Depok,Bogor,Malang,Makassar,Palembang,Balikpapan,South Tangerang
Iran|IR|IRR|Persia,Islamic Republic of Iran|Tehran=Teheran,Mashhad,Isfahan=Esfahan,Shiraz,Tabriz,Karaj,Qom,Ahvaz
Iraq|IQ|IQD||Baghdad,Erbil=Arbil,Basra=Basrah,Sulaymaniyah,Mosul,Najaf,Karbala
Ireland|IE|EUR|Republic of Ireland,Eire|Dublin=Baile Átha Cliath,Cork,Galway,Limerick,Waterford,Athlone,Dundalk,Sligo,Kilkenny,Letterkenny,Shannon,Drogheda,Maynooth,Leixlip
+Isle of Man|IM|GBP||Douglas,Ramsey,Castletown
Israel|IL|ILS||Tel Aviv=Tel Aviv-Yafo=Tel-Aviv,Jerusalem,Haifa,Herzliya,Petah Tikva=Petach Tikva,Ramat Gan,Be'er Sheva=Beersheba,Ra'anana,Netanya,Rehovot,Yokneam,Hod HaSharon,Rishon LeZion,Kfar Saba
Italy|IT|EUR|Italia|Milan=Milano,Rome=Roma,Turin=Torino,Bologna,Firenze=Florence,Naples=Napoli,Genoa=Genova,Padua=Padova,Verona,Venice=Venezia,Bari,Trieste,Modena,Parma,Brescia,Bergamo,Pisa,Palermo,Catania,Trento,Monza,Reggio Emilia,Vicenza,Cagliari,Ancona,Treviso,Tognana
Ivory Coast|CI|XOF|Cote d Ivoire,Cote dIvoire|Abidjan,Yamoussoukro,Bouaké,San-Pédro
Jamaica|JM|JMD||Kingston,Montego Bay,Portmore,Spanish Town,Mandeville
Japan|JP|JPY|Nippon,Nihon,日本|Tokyo=東京=Tokio,Osaka=大阪,Yokohama,Nagoya,Fukuoka,Kyoto,Kobe,Kawasaki,Sapporo,Sendai,Hiroshima,Tsukuba,Saitama,Chiba,Hamamatsu,Kitakyushu,Okayama,Kumamoto,Niigata,Shizuoka,Naha=Okinawa
Jersey|JE|GBP||St. Helier,St. Brelade,St. Saviour
Jordan|JO|JOD||Amman,Zarqa,Irbid,Aqaba
Kazakhstan|KZ|KZT||Almaty=Alma-Ata,Astana=Nur-Sultan,Shymkent,Karaganda,Atyrau,Aktau,Aktobe
Kenya|KE|KES||Nairobi,Mombasa,Kisumu,Nakuru,Eldoret,Thika
Kiribati|KI|AUD||South Tarawa=Tarawa,Betio,Bikenibeu
Kosovo|XK|EUR|Kosova|Pristina=Prishtina,Prizren,Peja,Ferizaj,Gjakova
Kuwait|KW|KWD||Kuwait City=Al Kuwait,Salmiya,Hawalli,Farwaniya,Al Ahmadi,Jahra
Kyrgyzstan|KG|KGS|Kirghizia|Bishkek,Osh,Jalal-Abad,Karakol
Laos|LA|LAK|Lao PDR|Vientiane,Luang Prabang,Savannakhet,Pakse
Latvia|LV|EUR|Latvija|Riga,Daugavpils,Liepāja,Jelgava,Ventspils
Lebanon|LB|LBP|Liban|Beirut=Beyrouth,Tripoli,Sidon=Saida,Zahle,Jounieh
Lesotho|LS|LSL|Basutoland|Maseru,Teyateyaneng,Leribe
Liberia|LR|LRD||Monrovia,Gbarnga,Buchanan
Libya|LY|LYD||Tripoli,Benghazi,Misrata,Bayda
Liechtenstein|LI|CHF||Vaduz,Schaan,Balzers
Lithuania|LT|EUR|Lietuva|Vilnius,Kaunas,Klaipėda,Šiauliai,Panevėžys
Luxembourg|LU|EUR|Luxemburg|Luxembourg City=Luxembourg=Luxemburg,Esch-sur-Alzette,Differdange,Dudelange,Bettembourg
Macau|MO|MOP|Macao,Macau SAR China|Macau=Macao,Taipa,Cotai
Madagascar|MG|MGA||Antananarivo,Toamasina,Antsirabe,Mahajanga
Malawi|MW|MWK|Nyasaland|Lilongwe,Blantyre,Mzuzu,Zomba
Malaysia|MY|MYR||Kuala Lumpur=WP Kuala Lumpur=Bukit Jalil KL=Bukit Jalil=KL,Petaling Jaya=PJ,George Town=Penang=Georgetown,Johor Bahru=JB,Cyberjaya,Shah Alam,Subang Jaya,Bayan Lepas,Batu Kawan,Ipoh,Kuching,Kota Kinabalu,Putrajaya,Melaka=Malacca,Kulim,Klang,Seremban,Kuantan,Miri
+Maldives|MV|MVR||Malé,Addu City,Hulhumalé
Mali|ML|XOF||Bamako,Sikasso,Ségou,Kayes
Malta|MT|EUR||Valletta,Sliema,St. Julian's,Birkirkara,Msida,Gżira
+Marshall Islands|MH|USD||Majuro,Ebeye
Mauritania|MR|MRU||Nouakchott,Nouadhibou,Rosso
Mauritius|MU|MUR|Maurice|Port Louis,Ebene,Curepipe,Quatre Bornes,Vacoas
Mexico|MX|MXN|Mejico|Mexico City=Ciudad de México=CDMX,Guadalajara,Monterrey,Querétaro=Santiago de Querétaro,Puebla,Tijuana,Mérida,León,San Luis Potosí,Ciudad Juárez=Juarez,Aguascalientes,Cancún,Toluca,Hermosillo,Chihuahua,Saltillo,Zapopan,Mexicali,Culiacán,Veracruz,San Pedro Garza García
Micronesia|FM|USD|Federated States of Micronesia|Palikir,Weno,Kolonia
Moldova|MD|MDL|Republic of Moldova|Chișinău=Kishinev,Bălți,Tiraspol,Cahul
Monaco|MC|EUR||Monaco=Monaco-Ville,Monte Carlo,La Condamine,Fontvieille
Mongolia|MN|MNT||Ulaanbaatar=Ulan Bator,Erdenet,Darkhan
Montenegro|ME|EUR|Crna Gora|Podgorica,Budva,Nikšić,Bar,Herceg Novi,Tivat
Morocco|MA|MAD|Maroc|Casablanca,Rabat,Tangier=Tanger,Marrakesh=Marrakech,Fez=Fes,Agadir,Kenitra,Oujda,Meknes,Tétouan
Mozambique|MZ|MZN||Maputo,Beira,Nampula,Matola,Pemba
Myanmar|MM|MMK|Burma|Yangon=Rangoon,Mandalay,Naypyidaw=Naypyitaw,Mawlamyine
Namibia|NA|NAD|South West Africa|Windhoek,Walvis Bay,Swakopmund,Oshakati,Rundu
Nauru|NR|AUD||Yaren,Denigomodu,Aiwo
Nepal|NP|NPR||Kathmandu=Katmandu,Lalitpur=Patan,Pokhara,Bharatpur,Biratnagar,Butwal,Birgunj,Dharan
+Netherlands|NL|EUR|Holland,Nederland|Amsterdam,Rotterdam,The Hague=Den Haag='s-Gravenhage=Hague,Utrecht,Eindhoven,Delft,Groningen,Haarlem,Leiden,Tilburg,Breda,Nijmegen,Arnhem,Amersfoort,Almere,Hoofddorp,Schiphol,Maastricht,Enschede,Den Bosch='s-Hertogenbosch,Hilversum,Apeldoorn,Zwolle,Veldhoven,Amstelveen,Nieuwegein,Breukelen,Nuenen
New Zealand|NZ|NZD|Aotearoa|Auckland,Wellington,Christchurch,Hamilton,Tauranga,Dunedin,Palmerston North,Queenstown,Napier,Nelson,New Plymouth,Rotorua,Invercargill
Nicaragua|NI|NIO||Managua,León,Granada,Masaya
Niger|NE|XOF||Niamey,Zinder,Maradi,Agadez
Nigeria|NG|NGN|Naija|Lagos,Abuja,Port Harcourt,Ibadan,Kano,Enugu,Benin City,Kaduna,Abeokuta,Ilorin,Uyo,Jos,Owerri,Warri,Calabar
North Korea|KP|KPW|DPRK|Pyongyang,Hamhung,Chongjin,Wonsan
North Macedonia|MK|MKD|Macedonia,FYROM|Skopje,Bitola,Ohrid,Tetovo,Kumanovo,Prilep
Norway|NO|NOK|Norge|Oslo,Bergen,Trondheim,Stavanger,Drammen,Kristiansand,Tromsø,Fredrikstad,Sandnes,Ålesund,Bodø,Lysaker,Fornebu,Kongsberg,Horten
Oman|OM|OMR||Muscat=Masqat,Sohar,Salalah,Nizwa,Sur,Duqm
Pakistan|PK|PKR||Karachi,Lahore,Islamabad,Rawalpindi,Faisalabad,Peshawar,Multan,Sialkot,Hyderabad,Gujranwala,Quetta,Abbottabad,Bahawalpur,Sargodha,Sukkur
Palau|PW|USD|Belau|Koror,Ngerulmud,Airai
Palestine|PS|ILS|State of Palestine,Palestinian Territories,West Bank|Ramallah,Gaza,Nablus,Hebron,Bethlehem,Jenin
Panama|PA|PAB||Panama City=Ciudad de Panamá,Colón,David,Santiago,La Chorrera
Papua New Guinea|PG|PGK|PNG|Port Moresby,Lae,Mount Hagen,Madang
Paraguay|PY|PYG||Asunción,Ciudad del Este,Encarnación,San Lorenzo,Luque
Peru|PE|PEN||Lima,Arequipa,Trujillo,Cusco=Cuzco,Piura,Chiclayo,Huancayo,Iquitos,Tacna,Callao
+Philippines|PH|PHP|Pilipinas,PHL|Metro Manila,Makati,Taguig=BGC=Bonifacio Global City,Quezon City=QC,Manila=Maynila,Cebu City=Cebu,Pasig,Davao City=Davao,Mandaluyong,Pasay,Parañaque,Muntinlupa=Alabang,Clark,Angeles City,Iloilo City=Iloilo,Bacolod,Baguio,Cagayan de Oro,Lapu-Lapu,Santa Rosa,Calamba,Dumaguete,Zamboanga City,General Santos
Poland|PL|PLN|Polska|Warsaw=Warszawa,Kraków=Cracow,Wrocław=Breslau,Gdańsk=Danzig,Poznań,Łódź,Katowice,Gdynia,Lublin,Szczecin=Stettin,Rzeszów,Gliwice,Bydgoszcz,Bielsko-Biała,Białystok,Toruń,Olsztyn,Kielce,Częstochowa,Opole,Sopot,Zabrze,Tychy,Zielona Góra,Radom,Jelenia Góra
Portugal|PT|EUR||Lisbon=Lisboa,Porto=Oporto,Braga,Aveiro,Coimbra,Matosinhos,Oeiras,Faro,Funchal=Madeira,Leiria,Setúbal,Guimarães,Maia,Vila Nova de Gaia,Viseu,Évora,Viana do Castelo,Covilhã,Ovar,Cacia,Leça do Balio
Puerto Rico|PR|USD||San Juan,Ponce,Bayamón,Mayagüez,Caguas
Qatar|QA|QAR||Doha=Ad Dawhah,Al Rayyan,Lusail,Al Wakrah,Al Khor
+Republic of the Congo|CG|XAF|Congo,Congo Brazzaville,Congo Republic|Brazzaville,Pointe-Noire,Dolisie
Romania|RO|RON||Bucharest=București=Bucuresti,Cluj-Napoca=Cluj=Kolozsvar,Timișoara,Iași=Jassy,Brașov,Sibiu,Craiova,Constanța,Oradea,Ploiești,Pitești,Galați,Târgu Mureș,Arad,Suceava
Russia|RU|RUB|Russian Federation,Rossiya|Moscow=Moskva,Saint Petersburg=St. Petersburg=St Petersburg=Leningrad,Novosibirsk,Yekaterinburg=Ekaterinburg,Kazan,Nizhny Novgorod,Samara,Rostov-on-Don,Innopolis,Krasnodar,Perm,Voronezh,Ufa,Vladivostok,Chelyabinsk,Omsk,Krasnoyarsk,Tomsk
Rwanda|RW|RWF||Kigali,Huye=Butare,Musanze,Rubavu
Saint Kitts and Nevis|KN|XCD|St Kitts,St Kitts and Nevis|Basseterre,Charlestown
Saint Lucia|LC|XCD|St Lucia|Castries,Vieux Fort,Gros Islet,Soufrière
Saint Vincent and the Grenadines|VC|XCD|St Vincent,Saint Vincent|Kingstown,Georgetown,Arnos Vale
Samoa|WS|WST|Western Samoa|Apia,Vaitele,Faleula
San Marino|SM|EUR||San Marino,Serravalle,Borgo Maggiore
São Tomé and Príncipe|ST|STN||São Tomé,Neves,Santo António
Saudi Arabia|SA|SAR|KSA,Kingdom of Saudi Arabia,Saudi|Riyadh=Riyad=Ar Riyad,Jeddah=Jiddah=Jedda,Dammam=Ad Dammam,Al Khobar=Khobar,Dhahran,Mecca=Makkah,Medina=Madinah,Jubail=Al Jubail,Yanbu,Tabuk,Buraydah,Abha,Taif
Senegal|SN|XOF||Dakar,Thiès,Saint-Louis,Touba,Diamniadio
Serbia|RS|RSD|Srbija|Beograd=Belgrade,Novi Sad,Niš,Kragujevac,Subotica,Čačak,Zrenjanin,Šimanovci
+Seychelles|SC|SCR||Victoria,Anse Boileau,Beau Vallon
Sierra Leone|SL|SLE||Freetown,Bo,Kenema,Makeni
Singapore|SG|SGD|Singapura,SGP,新加坡|Singapore=Singapore City
Slovakia|SK|EUR|Slovak Republic,Slovensko|Bratislava=Pressburg,Košice,Žilina,Prešov,Nitra,Trnava,Banská Bystrica,Trenčín
Slovenia|SI|EUR|Slovenija|Ljubljana,Maribor,Celje,Kranj,Koper,Novo Mesto
+Solomon Islands|SB|SBD||Honiara,Gizo,Auki
Somalia|SO|SOS|Somaliland|Mogadishu=Muqdisho,Hargeisa,Bosaso,Kismayo
South Africa|ZA|ZAR|Mzansi|Johannesburg=Joburg=Jozi,Cape Town=Kaapstad,Pretoria=Tshwane,Durban=eThekwini,Sandton,Centurion,Midrand,Gqeberha=Port Elizabeth,Stellenbosch,Bloemfontein,East London,Pietermaritzburg,Polokwane,Mbombela=Nelspruit,Rustenburg,Kimberley,George
South Korea|KR|KRW|Korea,Republic of Korea,ROK,S Korea,Korea South,대한민국|Seoul=서울,Busan=Pusan,Pangyo,Incheon,Seongnam,Daejeon=Taejon,Suwon,Daegu=Taegu,Gwangju=Kwangju,Ulsan,Hwaseong,Pyeongtaek,Changwon,Yongin,Goyang,Cheongju,Pohang,Icheon,Sejong,Jeju City=Jeju
South Sudan|SS|SSP||Juba,Wau,Malakal
Spain|ES|EUR|Espana,Espagne|Madrid,Barcelona,Valencia,Málaga,Seville=Sevilla,Bilbao=Bilbo,Zaragoza=Saragossa,Alicante=Alacant,Palma=Palma de Mallorca,Granada,Murcia,Valladolid,Vigo,A Coruña=La Coruna,San Sebastián=Donostia,Santander,Pamplona,Oviedo,Gijón,Las Palmas=Las Palmas de Gran Canaria,Santa Cruz de Tenerife=Tenerife,Córdoba,Salamanca,Vitoria-Gasteiz=Vitoria,Alcobendas,Sant Cugat del Vallès=Sant Cugat,Cornellà de Llobregat=Cornella,Girona,Tarragona
Sri Lanka|LK|LKR|Ceylon|Colombo,Kandy,Galle,Sri Jayawardenepura Kotte=Kotte,Negombo,Jaffna,Moratuwa,Kurunegala
Sudan|SD|SDG||Khartoum,Omdurman,Port Sudan,Kassala
Suriname|SR|SRD|Surinam|Paramaribo,Lelydorp,Nieuw Nickerie
Sweden|SE|SEK|Sverige|Stockholm,Gothenburg=Göteborg=Goteborg,Malmö,Uppsala,Lund,Linköping,Västerås,Örebro,Solna,Kista,Helsingborg,Jönköping,Umeå,Luleå,Norrköping,Södertälje,Karlstad,Gävle,Sundsvall,Borås,Växjö,Halmstad,Skellefteå,Tranås,Oxie
Switzerland|CH|CHF|Swiss Confederation,Schweiz,Suisse,Svizzera|Zurich=Zürich=Zuerich,Geneva=Genève=Genf,Basel=Bâle,Lausanne,Bern=Berne,Zug,Lucerne=Luzern,Lugano,Winterthur,St. Gallen=Sankt Gallen,Neuchâtel,Fribourg,Baden,Biel=Bienne,Schaffhausen,Sion,Chur
Syria|SY|SYP||Damascus,Aleppo,Homs,Latakia,Hama
Taiwan|TW|TWD|Republic of China,Taiwan ROC,台灣|Taipei=台北,Hsinchu,New Taipei City=New Taipei,Taichung,Kaohsiung,Tainan,Taoyuan,Zhubei,Keelung
Tajikistan|TJ|TJS||Dushanbe,Khujand,Bokhtar,Kulob
Tanzania|TZ|TZS|United Republic of Tanzania|Dar es Salaam,Dodoma,Arusha,Mwanza,Zanzibar City=Zanzibar,Mbeya,Moshi
Thailand|TH|THB|Siam|Bangkok=Krung Thep=BKK,Chiang Mai=Chiangmai,Phuket,Nonthaburi,Chonburi=Chon Buri,Rayong,Pattaya,Samut Prakan,Khon Kaen,Hat Yai,Ayutthaya,Nakhon Ratchasima=Korat
Timor-Leste|TL|USD|East Timor|Dili,Baucau,Maliana
Togo|TG|XOF||Lomé,Sokodé,Kara
Tonga|TO|TOP||Nukuʻalofa=Nukualofa,Neiafu,Pangai
Trinidad and Tobago|TT|TTD|Trinidad,Tobago|Port of Spain,San Fernando,Chaguanas,Arima,Scarborough
Tunisia|TN|TND|Tunisie|Tunis,Sfax,Sousse,Ariana,Monastir,Bizerte
Turkey|TR|TRY|Türkiye,Turkiye|Istanbul=Constantinople,Ankara,Izmir=Smyrna,Bursa,Antalya,Kocaeli=Izmit,Gebze,Adana,Konya,Gaziantep,Eskişehir,Kayseri,Mersin,Sakarya,Trabzon,Samsun
Turkmenistan|TM|TMT||Ashgabat,Türkmenabat,Mary,Balkanabat
Tuvalu|TV|AUD||Funafuti,Vaiaku
Uganda|UG|UGX||Kampala,Entebbe,Jinja,Gulu,Mbarara
Ukraine|UA|UAH|Ukraina|Kyiv=Kiev,Lviv=Lvov,Kharkiv=Kharkov,Dnipro=Dnipropetrovsk,Odesa=Odessa,Vinnytsia,Ivano-Frankivsk,Zaporizhzhia,Chernivtsi,Uzhhorod,Ternopil,Poltava
+United Arab Emirates|AE|AED|UAE,Emirates,U.A.E.|Dubai=迪拜,Abu Dhabi=Abudhabi,Sharjah,Ajman,Ras Al Khaimah,Al Ain,Fujairah,Umm Al Quwain
+United Kingdom|GB|GBP|UK,Great Britain,Britain,England,Scotland,Wales,Northern Ireland,U.K.,GBR|London=Londres=Greater London,Manchester,Birmingham,Edinburgh,Cambridge,Bristol,Leeds,Glasgow,Oxford,Reading,Belfast,Cardiff,Liverpool,Newcastle upon Tyne=Newcastle,Nottingham,Sheffield,Milton Keynes,Brighton,Southampton,Leicester,Coventry,Guildford,Slough,Aberdeen,York,Bath,Swindon,Portsmouth,Norwich,Exeter,Cheltenham,Warwick,Derby,Basingstoke,Crawley,Watford,Swansea,Dundee,Bournemouth,Warrington,Stevenage,Wolverhampton,Hull=Kingston upon Hull,Peterborough,Plymouth,Farnborough,Stoke-on-Trent,Sunderland,Luton,Bradford,Maidenhead
+United States|US|USD|USA,US,America,United States of America,U.S.,U.S.A.,The States|New York=New York City=NYC=Manhattan=Brooklyn=纽约,San Francisco=SF=San Fran=US/San Francisco=旧金山,Seattle=西雅图,Los Angeles=LA=洛杉矶,Boston,Chicago,Austin,San Jose,Washington=Washington DC=Washington D.C.=DC=D.C.=DC Metro,Atlanta,Dallas,Houston,Denver,San Diego,Philadelphia=Philly,Miami,Mountain View,Palo Alto,Sunnyvale,Santa Clara,Menlo Park,Cupertino,Redmond,Bellevue,Phoenix,Charlotte,Raleigh,Durham,Minneapolis,Portland,Detroit,Nashville,Pittsburgh,Salt Lake City,Tampa,Orlando,Columbus,Indianapolis,Baltimore,San Antonio,Kansas City,St. Louis=Saint Louis,Cincinnati,Cleveland,Las Vegas,Sacramento,Oakland,Milwaukee,Jacksonville,Richmond,Cambridge,Irvine,Plano,Fremont,San Mateo,Redwood City,South San Francisco,Santa Monica,Boulder,Ann Arbor,Madison,Jersey City,Newark,Princeton,Stamford,Hartford,Providence,New Haven,Arlington,Reston,McLean=Mclean,Fairfax,Ashburn,Chantilly,Bethesda,Rockville,Columbia,Aberdeen Proving Ground,Virginia Beach,Fort Lauderdale,Boca Raton,West Palm Beach,St. Petersburg,Scottsdale,Tempe,Tucson,Albuquerque,El Paso,Fort Worth,Irving,Frisco,Oklahoma City,Tulsa,Omaha,Des Moines,Memphis,Louisville,Lexington,New Orleans,Birmingham,Huntsville,Greenville,Charleston,Savannah,Buffalo,Rochester,Albany,Syracuse,Honolulu,Anchorage,Boise,Spokane,Reno,Colorado Springs,Fort Collins,Santa Barbara,Pasadena,Long Beach,Glendale,Anaheim,Berkeley,Pleasanton,Fresno,Bakersfield,Riverside,Bentonville,Little Rock,Baton Rouge,Jackson,Knoxville,Chattanooga,Dayton,Toledo,Akron,Grand Rapids,Lansing,Springfield,Lincoln,Wichita,Olathe,Overland Park,Sioux Falls,Fargo,Burlington,Portsmouth,Manchester,Wilmington,Harrisburg,Wyomissing,Plymouth,Hopkins,Auburn Hills,Canton,Noblesville,Vernon Hills,Elk Grove Village,Edwardsville,Maryland Heights,Delavan,Greene,Liberty,Woodruff,Fort Mill,Milledgeville,Alabaster,Hockley,Abilene,Monterey Park,City of Industry,Belmont,Fairmount,Casper=Casper Wyoming,Cheyenne,Billings,Missoula,Pocatello=Pocatello Creek Idaho,Kuna=Kuna Idaho,Hyrum=Hyrum Utah,Provo,Lehi,North Charleston
Uruguay|UY|UYU||Montevideo,Punta del Este,Salto,Paysandú,Maldonado
Uzbekistan|UZ|UZS||Tashkent=Toshkent,Samarkand,Bukhara,Namangan,Andijan,Fergana
Vanuatu|VU|VUV|New Hebrides|Port Vila,Luganville,Norsup
Vatican City|VA|EUR|Holy See,Vatican|Vatican City
Venezuela|VE|VES||Caracas,Maracaibo,Valencia,Barquisimeto,Maracay,Mérida,Puerto Ordaz=Ciudad Guayana
Vietnam|VN|VND|Viet Nam|Ho Chi Minh City=Thành phố Hồ Chí Minh=Saigon=HCMC=HCM City=Ho Chi Minh=TP HCM,Hanoi=Ha Noi=Hà Nội,Da Nang=Đà Nẵng=Danang,Hai Phong=Haiphong,Can Tho,Nha Trang,Hue,Bien Hoa,Thu Dau Mot=Binh Duong,Vung Tau,Bac Ninh,Quy Nhon,Da Lat=Dalat
Yemen|YE|YER||Sana'a=Sanaa,Aden,Taiz,Al Hudaydah=Hodeidah,Mukalla
Zambia|ZM|ZMW|Northern Rhodesia|Lusaka,Kitwe,Ndola,Livingstone,Kabwe
Zimbabwe|ZW|ZWG|Rhodesia|Harare=Salisbury,Bulawayo,Mutare,Gweru,Victoria Falls
`;
const pl_plain = text => String(text ?? "").normalize("NFKD").replace(/\p{M}/gu, "").toLowerCase().replace(/ł/g, "l").replace(/ø/g, "o").replace(/đ|ð/g, "d").replace(/æ/g, "ae").replace(/ß/g, "ss").replace(/ı/g, "i").replace(/[.'’‘ʻ`]/g, "").replace(/[-_\/]+/g, " ").replace(/\s+/g, " ").trim().replace(/^saint /, "st ");
const pl_ALIAS = [], pl_AT = new Map(), pl_CITY = new Map();
const PLACES = pl_TEXT.trim().split("\n").map((line, at) => {
  const [title, code, money, also, cities] = line.split("|"), name = title.replace("+", "");
  const place = { name, code, also: also ? also.split(",") : [], the: title[0] === "+", money, cities: [] };
  cities.split(",").forEach((row, rank) => { const [city, ...others] = row.split("="); place.cities.push(city); [city, ...others].forEach((word, i) => { const entry = { word: pl_plain(word), city, country: name, rank, main: i === 0, at }; pl_ALIAS.push(entry); if (!pl_CITY.has(entry.word)) pl_CITY.set(entry.word, []); const same = pl_CITY.get(entry.word); if (!same.some(one => one.city === city && one.country === name)) same.push(entry); }); });
  pl_AT.set(name, place); return place;
});
/** How much hiring happens there: only used to break ties. */
const pl_BIG = "United States,India,United Kingdom,Germany,Canada,Australia,United Arab Emirates,Singapore,France,Netherlands,Ireland,Spain,Poland,Switzerland,Sweden,Japan,China,Italy,Brazil,Saudi Arabia,Portugal,South Korea,Mexico,Hong Kong SAR China,Israel,Belgium,Austria,Denmark,Norway,Finland,Malaysia,Philippines,Indonesia,Vietnam,Thailand,New Zealand,South Africa,Qatar,Romania,Czechia,Hungary,Turkey,Pakistan,Bangladesh,Nigeria,Egypt,Kenya,Argentina,Colombia,Chile,Taiwan,Greece,Bulgaria,Ukraine,Sri Lanka,Nepal,Kuwait,Oman,Bahrain,Serbia,Croatia,Slovakia,Slovenia,Estonia,Lithuania,Latvia,Luxembourg,Peru,Costa Rica,Morocco,Russia,Georgia".split(",");
const pl_size = name => { const at = pl_BIG.indexOf(name); return at < 0 ? 99 : at; };
const pl_LAND = new Map();
for (const place of PLACES) for (const word of [place.name, ...place.also]) pl_LAND.set(pl_plain(word), place.name);
for (const place of PLACES) if (place.the) pl_LAND.set("the " + pl_plain(place.name), place.name);
pl_LAND.set("the uk", "United Kingdom"); pl_LAND.set("the us", "United States"); pl_LAND.set("the usa", "United States"); pl_LAND.set("the uae", "United Arab Emirates");
const pl_CODE = new Map(PLACES.map(place => [place.code, place.name]));

/* ---------- search ---------- */
const pl_ROWS = [0, 1, 2].map(() => new Uint8Array(200));
function pl_slips(a, b, most) {
  const wide = b.length; if (Math.abs(a.length - wide) > most) return most + 1;
  let [old, before, row] = pl_ROWS; for (let j = 0; j <= wide; j++) before[j] = j;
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
const pl_bits = word => { let bits = 0; for (let i = 0; i < word.length; i++) bits |= 1 << word.charCodeAt(i) - 97; return bits; };
const pl_count = bits => { let n = 0; while (bits) { bits &= bits - 1; n++; } return n; };
for (const entry of pl_ALIAS) entry.bits = pl_bits(entry.word);
/** Slips against a name, or against its beginning while someone is still typing. 9 means no. */
function pl_near(typed, bits, word, wordBits) {
  const most = typed.length < 4 ? 0 : typed.length < 7 ? 1 : 2; if (!most) return 9;
  let least = pl_count(bits ^ wordBits) > most * 2 ? 9 : pl_slips(typed, word, most);
  if (least > 1 && typed.length > 4 && word.length > typed.length && word[0] === typed[0]) least = Math.min(least, pl_slips(typed, word.slice(0, typed.length), 1) + .5);
  return least <= most ? least : 9;
}
/** Up to 8 countries for what was typed. Nothing typed gives the ones most people choose. */
function findCountry(query) {
  const raw = String(query ?? "").slice(0, 80).trim(), typed = pl_plain(raw).replace(/^the (?=\S)/, "");
  if (!typed) return raw ? [] : pl_BIG.slice(0, 8).map(name => pl_AT.get(name));
  const best = new Map(), give = (name, score) => { score -= pl_size(name) / 100; if (score > (best.get(name) ?? -1)) best.set(name, score); };
  const exact = pl_LAND.get(typed); if (exact) give(exact, 100);
  // "UK" and "US" are whole answers, not the start of Ukraine.
  if (exact && typed.length < 4 && pl_plain(exact) !== typed) return [pl_AT.get(exact)];
  if (/^[a-z]{2}$/i.test(raw) && pl_CODE.has(raw.toUpperCase())) give(pl_CODE.get(raw.toUpperCase()), raw === raw.toUpperCase() ? 95 : 78);
  const bits = pl_bits(typed);
  for (const [word, name] of pl_LAND) {
    const main = word === pl_plain(name);
    if (word.startsWith(typed)) give(name, main ? 90 : 80);
    else if (word.includes(" " + typed)) give(name, main ? 70 : 60);
    else { const slips = pl_near(typed, bits, word, pl_bits(word)); if (slips < 9) give(name, 50 - slips * 8 - (main ? 0 : 2)); }
  }
  return [...best].sort((a, b) => b[1] - a[1]).slice(0, 8).map(([name]) => pl_AT.get(name));
}
/** Up to 12 cities for what was typed. With a country and nothing typed, that country's biggest job places. */
function findCities(query, countryName) {
  let land = countryName ? pl_LAND.get(pl_plain(countryName)) : undefined; if (countryName && !land) return [];
  let raw = String(query ?? "").slice(0, 80).trim();
  if (raw.includes(",")) { const [first, ...rest] = raw.split(","), said = pl_LAND.get(pl_plain(rest.at(-1))); raw = first; if (said && !land) land = said; }
  const typed = pl_plain(raw), place = land && pl_AT.get(land);
  if (!typed) return place && !raw ? place.cities.slice(0, 12).map(city => ({ city, country: land })) : [];
  const best = new Map(), give = (entry, score) => { const key = entry.city + "|" + entry.country; score -= Math.min(entry.rank, 80) / 20 + Math.min(pl_size(entry.country), 60) / 12; if (score > (best.get(key)?.score ?? -99)) best.set(key, { entry, score }); };
  const list = land ? pl_ALIAS.filter(entry => entry.country === land) : pl_ALIAS;
  for (const entry of list) {
    if (entry.word === typed) give(entry, (entry.main ? 104 : 100) - Math.min(entry.rank, 80) / 20);
    else if (entry.word.startsWith(typed)) give(entry, entry.main ? 80 : 78);
    else if (entry.word.includes(" " + typed)) give(entry, 60);
  }
  if (best.size < 12) { const bits = pl_bits(typed); for (const entry of list) { const slips = pl_near(typed, bits, entry.word, entry.bits); if (slips < 9) give(entry, 48 - slips * 9); } }
  return [...best.values()].sort((a, b) => b.score - a.score).slice(0, 12).map(({ entry }) => ({ city: entry.city, country: entry.country }));
}

/* ---------- reading a line of text ---------- */
const pl_STATES = {
  "United States": "AL Alabama,AK Alaska,AZ Arizona,AR Arkansas,CA California=Calif=Bay Area=Silicon Valley,CO Colorado,CT Connecticut,DE Delaware,DC District of Columbia,FL Florida,GA Georgia,HI Hawaii,ID Idaho,IL Illinois,IN Indiana,IA Iowa,KS Kansas,KY Kentucky,LA Louisiana,ME Maine,MD Maryland,MA Massachusetts=Mass,MI Michigan,MN Minnesota,MS Mississippi,MO Missouri,MT Montana,NE Nebraska,NV Nevada,NH New Hampshire,NJ New Jersey,NM New Mexico,NY New York State,NC North Carolina,ND North Dakota,OH Ohio,OK Oklahoma,OR Oregon,PA Pennsylvania,RI Rhode Island,SC South Carolina,SD South Dakota,TN Tennessee,TX Texas,UT Utah,VT Vermont,VA Virginia,WA Washington State=Washington,WV West Virginia,WI Wisconsin,WY Wyoming",
  "Canada": "ON Ontario,QC Quebec=PQ,BC British Columbia,AB Alberta,MB Manitoba,SK Saskatchewan,NS Nova Scotia,NB New Brunswick,NL Newfoundland and Labrador=Newfoundland,PE Prince Edward Island=PEI,NT Northwest Territories,YT Yukon,NU Nunavut",
  "Australia": "NSW New South Wales,VIC Victoria,QLD Queensland,WA Western Australia,SA South Australia,TAS Tasmania,ACT Australian Capital Territory,NT Northern Territory",
  "India": "AP Andhra Pradesh,AR Arunachal Pradesh,AS Assam,BR Bihar,CG Chhattisgarh=Chattisgarh,GA Goa,GJ Gujarat,HR Haryana,HP Himachal Pradesh,JH Jharkhand,JK Jammu and Kashmir=Jammu & Kashmir,KA Karnataka,KL Kerala,MP Madhya Pradesh,MH Maharashtra,MN Manipur,ML Meghalaya,MZ Mizoram,NL Nagaland,OD Odisha=Orissa,PB Punjab,RJ Rajasthan,SK Sikkim,TN Tamil Nadu=Tamilnadu,TS Telangana=TG,TR Tripura,UP Uttar Pradesh,UK Uttarakhand=Uttaranchal,WB West Bengal,DL NCT of Delhi,LA Ladakh",
  "Pakistan": "PB Punjab,SD Sindh=Sind,KP Khyber Pakhtunkhwa=KPK,BA Balochistan",
  "United Kingdom": "- Greater Manchester=West Midlands=Kent=Essex=Berkshire=Hampshire=Oxfordshire=Cambridgeshire=West Yorkshire=South Yorkshire=Yorkshire=Merseyside=Lancashire=Cheshire=Devon=Dorset=Somerset=Norfolk=Suffolk=Hertfordshire=Buckinghamshire=Wiltshire=Tyne and Wear=East Sussex=West Sussex=Nottinghamshire=Leicestershire=Derbyshire=Gloucestershire=Warwickshire",
  "Germany": "- Bavaria=Bayern=Baden-Württemberg=Hesse=Hessen=North Rhine-Westphalia=Nordrhein-Westfalen=NRW=Lower Saxony=Niedersachsen=Saxony=Sachsen=Thuringia=Brandenburg=Rhineland-Palatinate=Schleswig-Holstein=Saxony-Anhalt",
  "France": "- Île-de-France=Auvergne-Rhône-Alpes=Occitanie=Nouvelle-Aquitaine=Provence-Alpes-Côte d'Azur=Hauts-de-France=Bretagne=Brittany=Normandy=Normandie=Grand Est=Pays de la Loire", "Spain": "- Catalonia=Cataluña=Catalunya=Andalusia=Andalucía=Comunidad de Madrid=Basque Country=País Vasco=Galicia",
  "Italy": "- Lombardy=Lombardia=Lazio=Piedmont=Piemonte=Veneto=Tuscany=Toscana=Emilia-Romagna=Campania=Sicily=Puglia", "Netherlands": "- North Holland=Noord-Holland=South Holland=Zuid-Holland=North Brabant=Noord-Brabant=Gelderland", "Brazil": "SP State of São Paulo,RJ State of Rio de Janeiro,MG Minas Gerais,RS Rio Grande do Sul,PR Paraná,SC Santa Catarina,PE Pernambuco,BA Bahia",
  "Mexico": "- Jalisco=Nuevo León=Estado de México=Baja California=Quintana Roo", "Malaysia": "- Selangor=Johor=Sabah=Sarawak=Perak=Pulau Pinang", "Ireland": "- County Dublin=Co Dublin=Leinster=Munster=County Cork=Co Cork=County Galway", "Poland": "- Mazowieckie=Masovian=Małopolska=Malopolskie=Dolnośląskie=Lower Silesia=Pomorskie=Wielkopolska=Silesia", "Switzerland": "- Vaud=Aargau=Ticino", "Indonesia": "- West Java=East Java=Central Java", "Philippines": "- NCR Philippines=National Capital Region=Laguna=Cavite=Luzon", "South Africa": "- Gauteng=Western Cape=KwaZulu-Natal=KZN=Eastern Cape", "Argentina": "- Buenos Aires Province", "New Zealand": "- Canterbury=Waikato=Otago", "Bangladesh": "- Dhaka Division", "Nigeria": "- Lagos State=Rivers State=FCT", "China": "- Guangdong=Jiangsu=Zhejiang=Sichuan=Hubei=Shandong=Fujian", "Japan": "- Kanagawa=Aichi=Hokkaido", "South Korea": "- Gyeonggi=Gyeonggi-do", "Sri Lanka": "- Western Province", "Nepal": "- Bagmati", "Belgium": "- Flanders=Vlaanderen=Wallonia",
};
const pl_REGION = new Map(), pl_SHORT = new Map(), pl_ONLY = new Map();
{ const add = (map, key, name) => { if (!map.has(key)) map.set(key, new Set()); map.get(key).add(name); };
  for (const [country, rows] of Object.entries(pl_STATES)) for (const row of rows.split(",")) { const [, code, names] = row.match(/^(\S+) (.*)$/); if (code !== "-") add(pl_SHORT, code, country); for (const name of names.split("=")) add(pl_REGION, pl_plain(name), country); }
  for (const [code, name] of pl_CODE) add(pl_SHORT, code, name);
  for (const [word, all] of pl_CITY) pl_ONLY.set(word, new Set(all.map(entry => entry.country))); }
/** Names shared by several countries where nearly everyone means one of them. The rest stay open. */
const pl_MEANT = new Map(Object.entries({ london: "United Kingdom", manchester: "United Kingdom", hyderabad: "India", vancouver: "Canada", barcelona: "Spain", valencia: "Spain", "santiago": "Chile", richmond: "United States", portsmouth: "United Kingdom", plymouth: "United Kingdom", aberdeen: "United Kingdom", milan: "Italy", brest: "France", bali: "Indonesia", la: "United States", "san juan": "Puerto Rico", "santa cruz": "Bolivia", patan: "Nepal", granada: "Spain", ncr: "India", scarborough: "Canada" }));
/** Countries that are also the city: "Singapore" fills both. */
const pl_BOTH = new Set(["Singapore", "Hong Kong SAR China", "Macau", "Monaco", "Gibraltar", "Vatican City"]);
/** Plain words: a city only when nothing else is written, or with a country or state beside them. */
const pl_DAILY = new Set("reading,nice,bath,split,bar,central,orange,essen,male,mary,bo,liberty,sur,clark,cork,hull,tours,admiralty,david,george,hue,sion,pau,colon,anand,nelson,wa".split(","));
/** Words that are also people, firms or things: never picked out of the middle of a sentence. */
const pl_WORDS = new Set("reading,nice,bath,split,bar,central,orange,essen,male,mary,bo,liberty,greene,lincoln,columbia,jackson,madison,george,david,victoria,nelson,salem,anand,kota,surrey,tours,pau,sion,cork,hull,derby,york,clark,durham,charlotte,sur,buchanan,wells,hue,admiralty,mobile,la,sf,dc,kl,pj,jb,qc,ncr,hyd,blr,rio,bern,wau,kara,osh,lae,arad,ajax,windsor,warwick,florence,verona,bristol,chester,regina,douglas,linden,livingstone,sucre,colon,santiago,san pedro,leon,natal,santos,mons,baden,lund,lens,liberta,paro,bata,georgetown,kingston,durg,gaya,belmont,hopkins,irving,arlington,houston,austin,dallas,orlando,sandton,jos,laval,maia,faro,milton keynes,moshi,taif,canton,alabaster,woodruff,fairmount,hamilton,burlington,frisco,scarborough,seria,encamp,hama,bodden town,neves,touba,jordan,chad,georgia,emirates,america,britain,england,wales,holland,guinea,jersey,trinidad,dominica,persia,tobago,clark".split(","));
const pl_LEAD = /^(?:(?:currently|now|presently)\s+)?(?:based (?:in|out of|at|near)|living in|lives? in|located (?:in|at)|residing in|resident of|from|in|at|near|location|address|current location|city|place|hometown|greater|relocated to|remote from|dist(?:rict)?)\s*[:\-]?\s+/i;
const pl_TAIL = /\s+(?:bay area|metropolitan(?: area| region)?|metro(?: area)?|area|region|city|district|dist|division|state|province|county|urban|rural|suburban|ncr)$/i;

/** The country and city a line of text names, or null. The city is always one from the list, or "". */
function readPlace(text) {
  const line = String(text ?? "").slice(0, 400); if (!line.trim()) return null;
  const parts = line.replace(/\S+@\S+|https?:\S+|\S+\.(?:com|in|io|dev|org|net)\b\S*/gi, ",").replace(/\b([A-Z]{2})-(?=[A-Z][a-z])/g, "$1,").replace(/\b[A-Z]{1,2}\d[A-Z\d]?\s*\d[A-Z]{2}\b|\b[A-Z]\d[A-Z]\s?\d[A-Z]\d\b/g, " ").replace(/\+?\d[\d\s()-]{2,}/g, " , ").split(/[,;|•·\n\t()\[\]\/:]+|\s+[-–—]+\s*|\s*[–—]\s*|\s*-\s+|\s{3,}/)
    .map(part => part.replace(/\b\d+(?:st|nd|rd|th)?\b(?! of)/gi, " ").replace(/^[\s.\-"'&]+|[\s\-"'&]+$/g, "").replace(/\s+/g, " ").trim()).filter(Boolean);
  const proof = [], cities = [];
  // "Walnut Creek, CA 94596": a state and a zip code settle the country even for a town that is not listed.
  const zip = line.match(/\b([A-Z]{2})[ ,]+\d{5}(?:-\d{4})?\b(?![ -]*\d)/); if (zip && zip[1] !== "DE" && pl_SHORT.get(zip[1])?.has("United States")) proof.push({ set: new Set(["United States"]), sure: true, at: 99 });
  const town = line.match(/^\s*\p{Lu}[\p{L}.' -]{2,28},\s*([A-Z]{2})\s*$/u); if (town && !/^(MS|OK|OR|HI)$/.test(town[1]) && pl_SHORT.get(town[1])?.size === 1 && pl_SHORT.get(town[1]).has("United States")) proof.push({ set: new Set(["United States"]), sure: true, at: 98 });
  const isShort = part => /^[A-Z]{2,3}\.?$/.test(part) && pl_SHORT.has(part.replace(".", ""));
  const look = (part, alone, first) => {
    const word = pl_plain(part), at = proof.length; let found = false, land = "";
    if (pl_LAND.has(word) && (alone || !pl_WORDS.has(word))) { const name = pl_LAND.get(word), set = new Set([name]); for (const other of pl_REGION.get(word) ?? []) set.add(other); proof.push({ set, land: name, sure: true, at }); land = name; found = true; }
    else if (pl_REGION.has(word) && !(first && pl_CITY.get(word)?.some(entry => entry.main))) { proof.push({ set: pl_REGION.get(word), sure: true, at }); found = true; }
    else if (isShort(part) && (!first || !pl_CITY.has(word))) { proof.push({ set: pl_SHORT.get(part.replace(".", "")), sure: false, at }); found = true; }
    if (pl_CITY.has(word) && (alone || !pl_WORDS.has(word)) && !(found && !land && !pl_CITY.get(word).some(entry => entry.main))) { cities.push({ word, land, said: part.toLowerCase() }); found = true; }
    return found;
  };
  parts.forEach((part, i) => {
    if (look(part, true, i === 0)) return;
    let cut = part; for (let turn = 0; turn < 3; turn++) { const next = cut.replace(pl_LEAD, "").replace(pl_TAIL, "").trim(); if (next === cut || !next) break; cut = next; if (look(cut, true, i === 0)) return; }
    // "Pune India", "HSR Layout Bengaluru", "San Jose CA": names inside a longer run of words.
    const words = cut.split(" "); if (words.length > 14) return; const lower = cut === cut.toLowerCase();
    for (let at = 0; at < words.length;) {
      let took = 0;
      for (let size = Math.min(5, words.length - at); size > 0 && !took; size--) {
        const run = words.slice(at, at + size).join(" ").replace(/[.]$/, "");
        if (!lower && !/^[A-Z\p{Lu}]/u.test(run) || /^(us|in|me|or|la|it|is|no|to)$/.test(run)) continue;
        if (size === 1 && isShort(run) && (at === 0 || !cities.length)) continue;
        // Everyday words count only when a country or state follows straight after.
        const next = words.slice(at + size).join(" "), backed = at === 0 && next && (pl_LAND.has(pl_plain(next)) || pl_REGION.has(pl_plain(next)) || isShort(next));
        if (look(run, !!backed, false)) took = size;
      }
      at += took || 1;
    }
  });
  if (!proof.length && !cities.length) return null;
  // Every clue that agrees narrows the answer; a clue that fits nothing else is dropped.
  let lands = null;
  for (const { set } of [...proof].sort((a, b) => b.sure - a.sure || a.set.size - b.set.size || b.at - a.at)) { const both = lands ? new Set([...lands].filter(name => set.has(name))) : set; if (both.size) lands = both; }
  const sure = proof.some(one => one.sure), answer = (homes, word, said) => {
    const names = [...new Set(homes.map(entry => entry.country))], pick = names.length === 1 ? homes[0] : homes.find(entry => entry.country === pl_MEANT.get(word));
    return pick ? { country: pick.country, city: pick.city } : { country: "", city: (homes.find(entry => entry.city.toLowerCase() === said) ?? homes.find(entry => entry.main) ?? homes[0]).city };
  };
  const usable = cities.filter(({ word, land }) => !(pl_DAILY.has(word) && !proof.length && parts.length > 1) && !(land && !pl_BOTH.has(land) && pl_CITY.get(word).every(entry => entry.country === land) && cities.filter(one => one.word === word).length < 2));
  for (const { word, said } of usable) { const homes = pl_CITY.get(word).filter(entry => !lands || lands.has(entry.country)); if (homes.length) return answer(homes, word, said); }
  if (sure) { const land = lands.size === 1 ? [...lands][0] : proof.find(one => one.land && lands.has(one.land))?.land; return land ? { country: land, city: "" } : null; }
  // Two letters alone ("IT", "CA") prove nothing: go by the city, or say nothing.
  return usable.length ? answer(pl_CITY.get(usable[0].word), usable[0].word, usable[0].said) : null;
}
/** A posting's spelling of a city ("WP Kuala Lumpur", "Cluj", "Mclean") as the list spells it; "" when it is not a listed city. */
function pl_cityName(city, country) { const homes = (pl_CITY.get(pl_plain(String(city).replace(/^[A-Z]{2}-/, ""))) ?? []).filter(entry => !country || entry.country === country); return homes[0]?.city ?? ""; }
/** "the United Kingdom", "India". */
function theCountry(name) { const land = pl_AT.get(name) ?? pl_AT.get(pl_LAND.get(pl_plain(name))), said = String(name ?? ""); return land?.the && !/^the /i.test(said) && !/^(england|scotland|wales|northern ireland|great britain|britain|america|holland|emirates)$/i.test(said.trim()) ? "the " + said : said; }
