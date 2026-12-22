---
layout: "cloudstack"
page_title: "Cloudstack: cloudstack_volume"
sidebar_current: "docs-cloudstack-cloudstack_volume"
description: |-
  Gets information about cloudstack volume.
---

# cloudstack_volume

Use this datasource to get information about a volume for use in other resources.

### Example Usage

```hcl
  data "cloudstack_volume" "volume-data-source"{
    filter{
    name = "name"
    value="TestVolume"
    }
  }
```

### Argument Reference

* `filter` - (Required) One or more name/value pairs to filter off of. You can apply filters on any exported attributes.
* `project` - (Optional) The name of the project to scope the lookup to. When omitted, the lookup returns volumes owned by the caller's account.

## Attributes Reference

The following attributes are exported:

* `name` - Name of the disk volume.
* `disk_offering_id` - ID of the disk offering.
* `zone_id` - ID of the availability zone.
* `project` - The name of the project the volume belongs to.
