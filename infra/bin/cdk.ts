#!/usr/bin/env node
import * as cdk from 'aws-cdk-lib/core';
import { VpcStack } from '../lib/vpc-stack';
import { ApiStack } from '../lib/api-stack';
import { DbStack } from '../lib/db-stack';
import { LogStack } from '../lib/log-stack';

const env = {account : process.env.CDK_DEFAULT_ACCOUNT, region: process.env.CDK_DEFAULT_REGION};
const app = new cdk.App();
const projectName = 'yasuneda';

const vpcStack = new VpcStack(app, 'VpcStack', {
  projectName,
  env: env,
});

new DbStack(app, 'DbStack', {
  projectName,
  env: env,
});

new LogStack(app, 'LogStack', {
  projectName,
  env: env,
});

// new ApiStack(app, 'ApiStack', {
//   projectName,
//   vpcId: vpcStack.vpc.ref,
//   privateSubnet1Id: vpcStack.privateSubnets1.ref,
//   privateSubnet2Id: vpcStack.privateSubnets2.ref,
//   env: env,
// });