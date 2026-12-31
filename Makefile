require = $(if $(strip $($(1))),,$(error $(1) is required for $(MAKECMDGOALS)))

# Deployment settings
ifneq ($(filter deploy-init deploy remove cdn-create cdn-update,$(MAKECMDGOALS)),)
$(call require,STAGE)
include $(STAGE).env
else ifneq ($(filter build local,$(or $(MAKECMDGOALS),build)),)
ifneq ($(strip $(STAGE)),)
-include $(STAGE).env
endif
endif

ifneq ($(filter deploy-init deploy,$(MAKECMDGOALS)),)
$(call require,DOMAIN_NAME)
$(call require,BUCKET_NAME)
$(call require,DISTRIBUTION_ID)
endif

# Override TTL only for local use: it also sets the EventBridge schedule.
local_ttl = $(if $(filter build local,$@),$(strip $(TTL)))
sam_parameters = $(strip \
	$(if $(strip $(DOMAIN_NAME)),"DomainName=$(DOMAIN_NAME)") \
	$(if $(strip $(BUCKET_NAME)),"BucketName=$(BUCKET_NAME)") \
	$(if $(strip $(DISTRIBUTION_ID)),"DistributionId=$(DISTRIBUTION_ID)") \
	$(if $(strip $(STAGE)),"Stage=$(STAGE)") \
	$(if $(local_ttl),"TTL=$(local_ttl)"))
sam_parameter_overrides = $(if $(sam_parameters),--parameter-overrides $(sam_parameters))

# SAM
build:
	sam build --template ./templates/sam.template.yaml $(sam_parameter_overrides)

local:
	sam local invoke "${FUNCTION}" $(sam_parameter_overrides)

validate:
	sam validate \
		--template ./templates/sam.template.yaml \
		--lint

deploy-init:
	sam deploy \
		--stack-name rito-news-feeds-${STAGE} \
		--config-env ${STAGE} \
		$(sam_parameter_overrides) \
		--capabilities CAPABILITY_NAMED_IAM \
		--guided

deploy:
	sam deploy \
		--stack-name rito-news-feeds-${STAGE} \
		--config-file ./samconfig.toml \
		--config-env ${STAGE} \
		$(sam_parameter_overrides)

remove:
	sam delete \
		--stack-name rito-news-feeds-${STAGE} \
		--config-file ./templates/samconfig.toml \
		--config-env ${STAGE}

# CDN
cdn-create:
	aws cloudformation create-stack \
		--stack-name rito-news-cdn-stack-${STAGE} \
		--template-body file://templates/cdn.template.yaml \
		--region us-east-1 \
		--capabilities CAPABILITY_NAMED_IAM \
		--parameters \
			ParameterKey=DomainName,ParameterValue=${DOMAIN_NAME} \
			ParameterKey=BucketName,ParameterValue=${BUCKET_NAME} \
			ParameterKey=Stage,ParameterValue=${STAGE}

cdn-update:
	aws cloudformation update-stack \
		--stack-name rito-news-cdn-stack-${STAGE} \
		--template-body file://templates/cdn.template.yaml \
		--region us-east-1 \
		--capabilities CAPABILITY_NAMED_IAM \
		--parameters \
			ParameterKey=DomainName,ParameterValue=${DOMAIN_NAME} \
			ParameterKey=BucketName,ParameterValue=${BUCKET_NAME} \
			ParameterKey=Stage,ParameterValue=${STAGE}

# Lambda builds (also called directly by SAM)
define build_lambda
$(call require,ARTIFACTS_DIR)
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -tags lambda.norpc -o "$(ARTIFACTS_DIR)/bootstrap" $(1)
endef

# League of Legends
build-LeagueOfLegendsStatusChecker:
	$(call build_lambda,./lol/status)

build-LeagueOfLegendsNewsChecker:
	$(call build_lambda,./lol/news)

build-LeagueOfLegendsEsportsChecker:
	$(call build_lambda,./lol/esports)

# VALORANT
build-VALORANTStatusChecker:
	$(call build_lambda,./val/status)

build-VALORANTNewsChecker:
	$(call build_lambda,./val/news)

build-VALORANTEsportsChecker:
	$(call build_lambda,./val/esports)

# Legends of Runeterra
build-LegendsOfRuneterraStatusChecker:
	$(call build_lambda,./lor/status)

build-LegendsOfRuneterraNewsChecker:
	$(call build_lambda,./lor/news)

# Teamfight Tactics
build-TeamfightTacticsNewsChecker:
	$(call build_lambda,./tft/news)

# Wild Rift
build-WildRiftStatusChecker:
	$(call build_lambda,./wr/status)

build-WildRiftNewsChecker:
	$(call build_lambda,./wr/news)

# Riot Games
build-RiotGamesNewsChecker:
	$(call build_lambda,./riotgames/news)

build-RiotGamesJobsChecker:
	$(call build_lambda,./riotgames/jobs)
