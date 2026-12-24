package main

import rego.v1

# Warn: Service LoadBalancer source ranges added
warn contains msg if {
    change := input.resource_changes[_]
    change.type == "Service" 
    change.change.actions[_] == "update"
    change.change.after.spec.type == "LoadBalancer"
    
    # Check if loadBalancerSourceRanges was added using changes field
    ranges_change := change.change.changes["spec.loadBalancerSourceRanges"]
    ranges_change.from == null  # Field was added
    
    msg := sprintf("Service '%s' in namespace '%s' now has loadBalancerSourceRanges restrictions", 
                   [change.name, change.namespace])
}

# Deny: Service with more than 5 ports
deny contains msg if {
    change := input.resource_changes[_]
    change.type == "Service"
    change.change.actions[_] in ["create", "update"]
    
    port_count := count(change.change.after.spec.ports)
    port_count > 5
    
    msg := sprintf("Service '%s' in namespace '%s' has %d ports, which exceeds the limit of 5", 
                   [change.name, change.namespace, port_count])
}
