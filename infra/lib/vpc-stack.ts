import * as cdk from 'aws-cdk-lib';
import { Construct } from 'constructs';
import * as ec2 from 'aws-cdk-lib/aws-ec2';

export interface VpcStackProps extends cdk.StackProps {
  projectName: string;
}

export class VpcStack extends cdk.Stack {
  public readonly vpc: ec2.CfnVPC;
  public readonly privateSubnets1: ec2.CfnSubnet;
  public readonly privateSubnets2: ec2.CfnSubnet;
  public readonly publicSubnets: ec2.CfnSubnet;

  constructor(scope: Construct, id: string, props: VpcStackProps) {
    super(scope, id, props);
    const projectName = props.projectName;

    // Create VPC
    this.vpc = new ec2.CfnVPC(this, 'VPC', {
      cidrBlock: '10.0.0.0/16',
      enableDnsHostnames: true,
      enableDnsSupport: true,
      tags: [
        {
          key: 'Name',
          value: `${projectName}-vpc`,
        },
      ],
    });

    const igw = new ec2.CfnInternetGateway(this, 'InternetGateway', {
      tags: [
        {
          key: 'Name',
          value: `${projectName}-igw`,
        },
      ],
    });
    
    new ec2.CfnVPCGatewayAttachment(this, 'VPCGatewayAttachment', {
      vpcId: this.vpc.ref,
      internetGatewayId: igw.ref,
    });

    // Create subnets
    this.privateSubnets1 = new ec2.CfnSubnet(this, 'PrivateSubnet1', {
      vpcId: this.vpc.ref,
      cidrBlock: '10.0.2.0/24',
      availabilityZone: cdk.Fn.select(0, cdk.Fn.getAzs()),
      tags: [
        {
          key: 'Name',
          value: `${projectName}-private-subnet-1`,
        },
      ],    
    });

    this.privateSubnets2 = new ec2.CfnSubnet(this, 'PrivateSubnet2', {
      vpcId: this.vpc.ref,
      cidrBlock: '10.0.3.0/24',
      availabilityZone: cdk.Fn.select(1, cdk.Fn.getAzs()),
      tags: [
        {
          key: 'Name',
          value: `${projectName}-private-subnet-2`,
        },
      ],
    });

    this.publicSubnets = new ec2.CfnSubnet(this, 'PublicSubnet', {
      vpcId: this.vpc.ref,
      cidrBlock: '10.0.1.0/24',
      availabilityZone: cdk.Fn.select(2, cdk.Fn.getAzs()),
      mapPublicIpOnLaunch: true,
      tags: [
        {
          key: 'Name',
          value: `${projectName}-public-subnet`,
        },
      ],
    });

    const natEip = new ec2.CfnEIP(this, 'NatEIP', {
      domain: 'vpc',
      tags: [
        {
          key: 'Name',
          value: `${projectName}-nat-eip`,
        },
      ],
    });

    const natGateway = new ec2.CfnNatGateway(this, 'NatGateway', {
      subnetId: this.publicSubnets.ref,
      allocationId: natEip.attrAllocationId,
      tags: [
        {
          key: 'Name',
          value: `${projectName}-nat-gateway`,
        },
      ],
    });

    // Create route tables
    const publicRouteTable = new ec2.CfnRouteTable(this, 'PublicRouteTable', {
      vpcId: this.vpc.ref,
        tags: [
            {
              key: 'Name',
                value: `${projectName}-public-rt`,
            },
        ],
    });

    new ec2.CfnRoute(this, 'PublicRoute', {
      routeTableId: publicRouteTable.ref,
      destinationCidrBlock: '0.0.0.0/0',
      gatewayId: igw.ref,
    });
    
    new ec2.CfnSubnetRouteTableAssociation(this, 'PublicSubnetRouteTableAssociation', {
      subnetId: this.publicSubnets.ref,
      routeTableId: publicRouteTable.ref,
    });

    const privateRouteTable = new ec2.CfnRouteTable(this, 'PrivateRouteTable', {
      vpcId: this.vpc.ref,
        tags: [
            {
              key: 'Name',
                value: `${projectName}-private-rt`,
            },
        ],
    });

    new ec2.CfnRoute(this, 'PrivateRoute', {
      routeTableId: privateRouteTable.ref,
      destinationCidrBlock: '0.0.0.0/0',
      natGatewayId: natGateway.ref,
    });
    
    new ec2.CfnSubnetRouteTableAssociation(this, 'PrivateSubnet1RouteTableAssociation', {
      subnetId: this.privateSubnets1.ref,
      routeTableId: privateRouteTable.ref,
    });

    new ec2.CfnSubnetRouteTableAssociation(this, 'PrivateSubnet2RouteTableAssociation', {
      subnetId: this.privateSubnets2.ref,
      routeTableId: privateRouteTable.ref,
    });
    
    new cdk.CfnOutput(this, 'VPCId', {
      value: this.vpc.ref,
      exportName: `${projectName}-vpc-id`,
    });

    new cdk.CfnOutput(this, 'PublicSubnetId', {
      value: this.publicSubnets.ref,
      exportName: `${projectName}-public-subnet-id`,
    });
    new cdk.CfnOutput(this, 'PrivateSubnet1Id', {
      value: this.privateSubnets1.ref,
      exportName: `${projectName}-private-subnet-1-id`,
    });
    new cdk.CfnOutput(this, 'PrivateSubnet2Id', {
      value: this.privateSubnets2.ref,
      exportName: `${projectName}-private-subnet-2-id`,
    });

  }
}