locals {
  requirements = [for item in [
    var.instance_categories != null ? {
      key      = "eks.amazonaws.com/instance-category"
      operator = "In"
      values   = var.instance_categories
    } : null,
    var.instance_families != null ? {
      key      = "eks.amazonaws.com/instance-family"
      operator = "In"
      values   = var.instance_families
    } : null,
    var.instance_generations != null ? {
      key      = "eks.amazonaws.com/instance-generation"
      operator = "In"
      values   = var.instance_generations
    } : null,
    var.instance_types != null ? {
      key      = "node.kubernetes.io/instance-type"
      operator = "In"
      values   = var.instance_types
    } : null,
    var.instance_cpus != null ? {
      key      = "eks.amazonaws.com/instance-cpu"
      operator = "In"
      values   = var.instance_cpus
    } : null,
    var.availability_zones != null ? {
      key      = "topology.kubernetes.io/zone"
      operator = "In"
      values   = var.availability_zones
    } : null,
    {
      key      = "kubernetes.io/arch"
      operator = "In"
      values   = var.instance_architectures
    },
    {
      key      = "karpenter.sh/capacity-type"
      operator = "In"
      values   = var.capacity_types
    }
  ] : item if item != null]
}
