**incident-dashboard**

I am devops engineer that need to monitor system. some time problem come from kubernetes, DB, Kafka, 3rd-party tools, our own Application, etc.
after this happen i solve the problem and remember it. sometime there is something close or similar alert/incident, sometime it is same service some is not.
I cannot remember anything or something that happen 2 years ago. i want system to help me track what just happen, what already solved, How I solve it, Who solve it.
if i can make skill md from the incident form investigate that already solve is best. i try to use JIRA but a lot of thing to put on there.
i will put what i can think
- add incident
- list incident
- delete incident (need to ask first)
- search incident (RAG, knowladge graph, lightRAG, wikilink,vector  whatever)
- count if it is same thing or very close (don't care what service)
- has date timestamp serviceName Cluster Namespace
- has tag for better search scope
- Dashboard like ROI, has graph for visual
- can plus another website inside it later when i have idea for another website i don't want to create another new website and add so many container on system. such as, trace metric like grafana, deployment detail show only lag image on kubernetes, etc
- create incident can upload image
- solve incident can upload image
- use AI 2 option (API_KEY env / api for local ai call to get data > analyze > POST api back)
- use AI for OCR image and put on incident detail for less input
