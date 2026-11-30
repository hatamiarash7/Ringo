# Ringo

Ringo lets people browse the public NLNOG RING directory and lets participants connect to a selected node over SSH.

## Language

### Directory and node status

**RING node**: A host listed in the NLNOG RING directory. Its full hostname identifies the SSH destination.

**Directory**: The public inventory of RING nodes, including their locations, addresses, and reported status.

**Snapshot**: A copy of the directory as of a particular fetch time. A cached snapshot can still be browsed if a later refresh fails.

**Active / Inactive**: The node's status in the directory. It is separate from the health reported for either address family.

**Has address**: The directory lists an address for the node in the selected family (IPv4 or IPv6). A listed address alone says nothing about reachability.

**Reported online / Reported offline**: The RING health report marks the node online or offline for a particular address family. A missing report is neither; none of these states is a live SSH check.

**Offline data**: Ringo is showing a previous snapshot after a refresh failed. This describes the freshness of the directory on screen, not the health of the nodes in it.

### Connections

**SSH address family**: The choice of Auto, IPv4, or IPv6 for a connection. Auto leaves the choice to OpenSSH; this setting is independent of which nodes the directory filters show.

**Dedicated agent**: An SSH agent reserved for Ringo's selected RING key and reused across connections during the same run. It is separate from the user's regular SSH agent.

**Agent forwarding**: Allowing the selected node to use the dedicated agent for onward SSH authentication. A direct connection leaves forwarding disabled.
