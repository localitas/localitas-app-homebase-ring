package ring

import client "github.com/localitas/localitas-go"

// roleSpec is what the plugin asks the cluster's admin for, its roles.json:
// it tells homebase, through homebase's cache, that its devices changed.
// The Ring login it reads is a person's vault credential, which the person
// shares with Localitas and the admin names in a role; no app asks for it.
var roleSpec = client.RoleSpec{Roles: []client.RoleRequest{{
	Name:        "hints",
	Description: "Tells homebase, in homebase's cache, that the Ring devices changed",
	Level:       client.ScopeWrite,
	Opens:       []string{"cache:" + homebaseDevicesCache},
}}}
