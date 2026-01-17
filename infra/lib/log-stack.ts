import * as cdk from 'aws-cdk-lib';
import { Construct } from 'constructs';
import * as logs from 'aws-cdk-lib/aws-logs';

export interface LogStackProps extends cdk.StackProps {
    projectName: string;
}

export class LogStack extends cdk.Stack {
    public readonly aiAgentLogGroup: logs.CfnLogGroup;
    public readonly greeterLogGroup: logs.CfnLogGroup;


    constructor(scope: Construct, id: string, props: LogStackProps){
        super(scope, id, props);

        const projectName = props.projectName;

        this.aiAgentLogGroup = new logs.CfnLogGroup(this, 'AIAgentLogGroup', {
            logGroupName: `/ecs/${projectName}-ai-agent`,
            retentionInDays: 7,
        });

        this.greeterLogGroup = new logs.CfnLogGroup(this, 'GreeterLogGroup', {
            logGroupName: `/ecs/${projectName}-greeter`,
            retentionInDays: 7,
        });

        new cdk.CfnOutput(this, 'AIAgentLogGroupName', {
            description: 'Log Group Name for AI Agent',
            value: this.aiAgentLogGroup.logGroupName || '',
            exportName: `${projectName}-ai-agent-log-group`,
        });

        new cdk.CfnOutput(this, 'GreeterLogGroupName', {
            description: 'Log Group Name for Greeter',
            value: this.greeterLogGroup.logGroupName || '',
            exportName: `${projectName}-greeter-log-group`,
        });

        new cdk.CfnOutput(this, 'AIAgentLogGroupArn', {
            description: 'ARN of AI Agent Log Group',
            value: this.aiAgentLogGroup.attrArn,
        });

        new cdk.CfnOutput(this, 'GreeterLogGroupArn', {
            description: 'ARN of Greeter Log Group',
            value: this.greeterLogGroup.attrArn,
        });
    }
}