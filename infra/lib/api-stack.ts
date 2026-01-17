import * as cdk from 'aws-cdk-lib';
import { Construct } from 'constructs';
import * as apigwv2 from 'aws-cdk-lib/aws-apigatewayv2';
import * as ec2 from 'aws-cdk-lib/aws-ec2';
import * as logs from 'aws-cdk-lib/aws-logs';

export interface ApiStackProps extends cdk.StackProps {
    projectName: string;
    vpcId: string;
    privateSubnet1Id: string;
    privateSubnet2Id: string;
}

export class ApiStack extends cdk.Stack {
    constructor(scope: Construct, id: string, props: ApiStackProps){
        super(scope, id, props);

        const projectName = props.projectName;
        const vpcId = props.vpcId;
        const privateSubnet1 = props.privateSubnet1Id;
        const privateSubnet2 = props.privateSubnet2Id;

        const vpcLinkSg = new ec2.CfnSecurityGroup(this, 'VpcLinkSecurityGroup', {
            vpcId: vpcId,
            groupDescription: `Security group for Greeter VPC Link`,
            securityGroupIngress: [
                {
                    ipProtocol: 'tcp',
                    fromPort: 80,
                    toPort: 80,
                    cidrIp: '10.0.0.0/16'
                },
            ],
            securityGroupEgress: [
                {
                    ipProtocol: '-1',
                    cidrIp: '0.0.0.0/0',
                },
            ]
        });

        const vpcLink = new apigwv2.CfnVpcLink(this, 'VpcLink',{
            name: `${projectName}-vpc-link`,
            subnetIds: [privateSubnet1, privateSubnet2],
            securityGroupIds: [vpcLinkSg.ref],
        });

        const httpApi = new apigwv2.CfnApi(this, 'HttpApi', {
            name: `${projectName}-api`,
            protocolType: 'HTTP',
            description: 'API Gateway for AI Agent Slack Integration',
            corsConfiguration: {
                allowCredentials: false,
                allowHeaders: ['*'],
                allowMethods: ['*'],
                allowOrigins: ['*'],
            },
        });

        const apiLogGroup = new logs.CfnLogGroup(this, 'ApiLogGroup', {
            logGroupName: `/aws/apigateway/${projectName}`,
            retentionInDays: 7,
        });

        const greeterIntegration = new apigwv2.CfnIntegration(this, 'GreeterIntegration', {
            apiId: httpApi.ref,
            integrationType: 'HTTP_PROXY',
            integrationUri: cdk.Fn.importValue(`${projectName}-greeter-alb-listener-arn`),
            integrationMethod: 'ANY',
            connectionType: 'VPC_LINK',
            connectionId: vpcLink.ref,
            payloadFormatVersion: '1.0',
        });

        new apigwv2.CfnRoute(this, 'SlackEventsRoute', {
            apiId: httpApi.ref,
            routeKey: 'POST /slack/events',
            target: `integrations/${greeterIntegration.ref}`,
        });

        new apigwv2.CfnRoute(this, 'SlackInteractiveRoute', {
            apiId: httpApi.ref,
            routeKey: 'POST /slack/interactive',
            target: `integrations/${greeterIntegration.ref}`,
        });

        new apigwv2.CfnRoute(this, 'HealthCheckRoute', {
            apiId: httpApi.ref,
            routeKey: 'GET /health',
            target: `integrations/${greeterIntegration.ref}`,
        });

        new apigwv2.CfnStage(this, 'ApiStage', {
            apiId: httpApi.ref,
            stageName: 'prod',
            autoDeploy: true,
            accessLogSettings: {
                destinationArn: apiLogGroup.attrArn,
                format: '$context.requestId $context.identity.sourceIp $context.httpMethod $context.routeKey $context.status $context.responseLength',
            },
        });

        new cdk.CfnOutput(this, 'ApiGatewayUrl', {
            value: `https://${httpApi.ref}.execute-api.${this.region}.amazonaws.com/prod/`,
            exportName: `${projectName}-api-url`,
        });

        new cdk.CfnOutput(this, 'SlackWebhookUrl', {
            value: `https://${httpApi.ref}.execute-api.${this.region}.amazonaws.com/prod/slack/events`,
            exportName: `${projectName}-slack-webhook-url`,
        });
    }
}