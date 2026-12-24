package main

import rego.v1

# Deny: HPA maxReplicas > 12
deny contains msg if {
    change := input.resource_changes[_]
    change.type == "HorizontalPodAutoscaler"
    change.change.actions[_] in ["create", "update"]
    
    maxReplicas := change.change.after.spec.maxReplicas
    maxReplicas > 12
    
    msg := sprintf("HPA '%s' in namespace '%s' has maxReplicas %d, which exceeds the limit of 12", 
                   [change.name, change.namespace, maxReplicas])
}

# Warn: HPA behavior added
warn contains msg if {
    change := input.resource_changes[_]
    change.type == "HorizontalPodAutoscaler"
    change.change.actions[_] == "update"
    
    # Check if any behavior fields were added using changes
    behavior_changes := [path |
        some path, field_change in change.change.changes
        startswith(path, "spec.behavior.")
        field_change.from == null  # Field was added
    ]
    count(behavior_changes) > 0
    
    msg := sprintf("HPA '%s' in namespace '%s' has %d new scaling behavior field(s)", 
                   [change.name, change.namespace, count(behavior_changes)])
}

# Deny: HPA scale-up percentage > 5%
deny contains msg if {
    change := input.resource_changes[_]
    change.type == "HorizontalPodAutoscaler"
    change.change.actions[_] == "update"
    
    # policies is an atomic list, so skiff reports the whole list as one change
    path := "spec.behavior.scaleUp.policies"
    policy := change.change.changes[path].to[_]
    policy.type == "Percent"
    policy.value > 5

    msg := sprintf("HPA '%s' has scale-up percentage %d%% which exceeds limit of 5%% (field: %s)",
                   [change.name, policy.value, path])
}

# Deny: HPA max replicas increased too much
deny contains msg if {
    change := input.resource_changes[_]
    change.type == "HorizontalPodAutoscaler"
    change.change.actions[_] == "update"
    
    # Check if maxReplicas changed and increased by more than 50%
    replica_change := change.change.changes["spec.maxReplicas"]
    replica_change.to > replica_change.from * 1.5  # More than 50% increase
    
    msg := sprintf("HPA '%s' maxReplicas increased from %d to %d (more than 50%% increase)", 
                   [change.name, replica_change.from, replica_change.to])
}

# Warn: HPA behavior changes
warn contains msg if {
    change := input.resource_changes[_]
    change.type == "HorizontalPodAutoscaler"
    change.change.actions[_] == "update"
    
    # Check if any behavior fields were added/modified
    behavior_changes := [path |
        some path, _ in change.change.changes
        startswith(path, "spec.behavior.")
    ]
    count(behavior_changes) > 0
    
    msg := sprintf("HPA '%s' has %d behavior field(s) modified - review carefully: %v", 
                   [change.name, count(behavior_changes), behavior_changes])
}
