import * as cdk from 'aws-cdk-lib';
import { Construct } from 'constructs';
import * as dynamodb from 'aws-cdk-lib/aws-dynamodb';
import * as ecr from 'aws-cdk-lib/aws-ecr';
import { BackupSelection } from 'aws-cdk-lib/aws-backup';

export interface DbStackProps extends cdk.StackProps {
    projectName: string;
}

export class DbStack extends cdk.Stack {
    public readonly conversationTable: dynamodb.CfnTable;
    public readonly aiAgentRepository: ecr.CfnRepository;
    public readonly greeterRepository: ecr.CfnRepository;
    constructor(scope: Construct, id: string, props: DbStackProps){
        super(scope, id, props);

        const projectName =  props.projectName;

        this.conversationTable = new dynamodb.CfnTable(this, 'ConversationTable', {
            tableName: `${projectName}-conversation-table`,
            billingMode: 'PAY_PER_REQUEST',
            attributeDefinitions: [
                { attributeName: 'thread_hash', attributeType: 'S' },
                { attributeName: 'received_at', attributeType: 'N' },
            ],
            keySchema: [
                { attributeName: 'thread_hash', keyType: 'HASH' },
                { attributeName: 'received_at', keyType: 'RANGE' },
            ],
            streamSpecification: {
                streamViewType: 'NEW_AND_OLD_IMAGES',
            },
            pointInTimeRecoverySpecification: {
                pointInTimeRecoveryEnabled: true,
            },
            tags: [{key: 'Name', value: `${projectName}-conversation-table`}],
        });


        this.aiAgentRepository = new ecr.CfnRepository(this, 'AIAgentRepository', {
            repositoryName: `${projectName}/ai-agent`,
            imageScanningConfiguration: {scanOnPush: true},
            lifecyclePolicy: {
                lifecyclePolicyText: JSON.stringify({
                    rules: [
                        {
                            rulePriority: 1,
                            description: 'Keep last 10 images',
                            selection: {
                                tagStatus: 'any',
                                countType: 'imageCountMoreThan',
                                countNumber: 10,
                            },
                            action: { type: 'expire' },
                        },
                    ],
                }),
            },
        });

        this.greeterRepository = new ecr.CfnRepository(this, 'GreeterRepository', {
            repositoryName: `${projectName}/greeter`,
            imageScanningConfiguration: {scanOnPush: true},
            lifecyclePolicy: {
                lifecyclePolicyText: JSON.stringify({
                    rules: [
                        {
                            rulePriority: 1,
                            description: 'Keep last 10 images',
                            selection: {
                                tagStatus: 'any',
                                countType: 'imageCountMoreThan',
                                countNumber: 10,
                            },
                            action: { type: 'expire' },
                        },
                    ],
                }),
            },
        });
        
        new cdk.CfnOutput(this, 'ConversationTableName', {
            description: 'DynamoDB Conversation Table Name',
            value: this.conversationTable.ref,
            exportName: `${projectName}-conversation-table-name`,
        });

        new cdk.CfnOutput(this, 'ConversationTableArn', {
            description: 'DynamoDB Conversation Table ARN',
            value: this.conversationTable.attrArn,
            exportName: `${projectName}-conversation-table-arn`,
        });

        new cdk.CfnOutput(this, 'AIAgentRepositoryUri', {
            description: 'AI Agenet ECR Repository URI',
            value: this.aiAgentRepository.attrRepositoryUri,
            exportName: `${projectName}-ai-agent-repo-uri`,
        });

        new cdk.CfnOutput(this, 'GreeterRepositoryUri', {
            description: 'Greeter ECR Repository URI',
            value: this.greeterRepository.attrRepositoryUri,
            exportName: `${projectName}-greeter-repo-uri`,
        }); 
    }

}