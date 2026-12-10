---
layout: "cloudstack"
page_title: "CloudStack: cloudstack_vpc"
sidebar_current: "docs-cloudstack-resource-vpc"
description: |-
  Creates a VPC.
---

# cloudstack_vpc

Creates a VPC.

## Example Usage

Basic usage:

```hcl
resource "cloudstack_vpc" "default" {
  name         = "test-vpc"
  cidr         = "10.0.0.0/16"
  vpc_offering = "Default VPC Offering"
  zone         = "zone-1"
}
```

With a custom MTU on the VPC router's public interface:

```hcl
resource "cloudstack_vpc" "default" {
  name         = "test-vpc"
  cidr         = "10.0.0.0/16"
  vpc_offering = "Default VPC Offering"
  zone         = "zone-1"
  public_mtu   = 1450
}
```

## Argument Reference

The following arguments are supported:

* `name` - (Required) The name of the VPC.

* `display_text` - (Optional) The display text of the VPC.

* `cidr` - (Required) The CIDR block for the VPC. Changing this forces a new
    resource to be created.

* `vpc_offering` - (Required) The name or ID of the VPC offering to use for this VPC.
    Changing this forces a new resource to be created.

* `network_domain` - (Optional) The default DNS domain for networks created in
    this VPC. Changing this forces a new resource to be created.

* `public_mtu` - (Optional) MTU of the VPC router's public interface, which is
    shared by all tiers of the VPC. If not set, CloudStack uses the zone setting
    `vr.public.interface.max.mtu` (1500 by default), and larger values are capped
    to it. The minimum is 68. Set the MTU of each tier with `private_mtu` on
    `cloudstack_network`. Can be changed in place, but CloudStack must apply the
    change on the running VPC router; a change it does not apply shows up as a
    diff again in the next plan. Requires CloudStack 4.18+.

* `project` - (Optional) The name or ID of the project to deploy this
    instance to. Changing this forces a new resource to be created.

* `zone` - (Required) The name or ID of the zone where this disk volume will be
    available. Changing this forces a new resource to be created.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the VPC.
* `display_text` - The display text of the VPC.
* `public_mtu` - The MTU of the VPC router's public interface.
* `source_nat_ip` - The source NAT IP assigned to the VPC.

## Import

VPCs can be imported; use `<VPC ID>` as the import ID. For
example:

```shell
terraform import cloudstack_vpc.default 84b23264-917a-4712-b8bf-cd7604db43b0
```

When importing into a project you need to prefix the import ID with the project name:

```shell
terraform import cloudstack_vpc.default my-project/84b23264-917a-4712-b8bf-cd7604db43b0
```
