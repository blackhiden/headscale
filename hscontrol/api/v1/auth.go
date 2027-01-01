// TODO(0.33): remove with /api/v1.

package apiv1

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/blackhiden/headscale/hscontrol/db"
	"github.com/blackhiden/headscale/hscontrol/scope"
	"github.com/blackhiden/headscale/hscontrol/state"
	"github.com/blackhiden/headscale/hscontrol/types"
	"github.com/blackhiden/headscale/hscontrol/util"
	"github.com/danielgtaylor/huma/v2"
	"github.com/rs/zerolog/log"
)

func init() {
	registrations = append(registrations, registerAuth)
}

// AuthRegisterRequestBody is the v1.AuthRegisterRequest body.
type AuthRegisterRequestBody struct {
	User   string `json:"user,omitempty"`
	AuthID string `json:"authId,omitempty"`
}

// AuthApproveRequestBody is the v1.AuthApproveRequest body.
type AuthApproveRequestBody struct {
	AuthID string `json:"authId,omitempty"`
}

// AuthRejectRequestBody is the v1.AuthRejectRequest body.
type AuthRejectRequestBody struct {
	AuthID string `json:"authId,omitempty"`
}

// PendingRegistration is a pending interactive node registration waiting for
// an administrator to accept or reject it.
type PendingRegistration struct {
	AuthID        string    `doc:"Registration auth ID"       json:"authId"`
	Hostname      string    `doc:"Requested hostname"         json:"hostname"`
	OS            string    `doc:"Client operating system"    json:"os"`
	RequestedTags []string  `doc:"Tags requested by the node" json:"requestedTags" nullable:"false"`
	MachineKey    string    `doc:"Machine public key"         json:"machineKey"`
	NodeKey       string    `doc:"Node public key"            json:"nodeKey"`
	ExpiresAt     time.Time `doc:"When the request expires"   json:"expiresAt"`
}

type (
	listPendingRegistrationsInput  struct{}
	listPendingRegistrationsOutput struct {
		Body struct {
			Registrations []PendingRegistration `json:"registrations" nullable:"false"`
		}
	}
)

type (
	authRegisterInput struct {
		Body AuthRegisterRequestBody
	}
	authRegisterOutput struct {
		Body struct {
			Node Node `json:"node"`
		}
	}
)

type (
	authApproveInput struct {
		Body AuthApproveRequestBody
	}
	authApproveOutput struct {
		Body struct{}
	}
)

type (
	authRejectInput struct {
		Body AuthRejectRequestBody
	}
	authRejectOutput struct {
		Body struct{}
	}
)

func registerAuth(api huma.API, b Backend) {
	huma.Register(api, huma.Operation{
		OperationID: "authRegister",
		Method:      http.MethodPost,
		Path:        "/api/v1/auth/register",
		Summary:     "Register node via auth flow",
		Tags:        []string{"Auth"},
		Security:    bearerAuth,
	}, func(ctx context.Context, in *authRegisterInput) (*authRegisterOutput, error) {
		// Malformed auth_id is 400; unknown user and missing pending session are
		// 404 via mapError, matching the Approve/Reject handlers.
		registrationID, err := types.AuthIDFromString(in.Body.AuthID)
		if err != nil {
			return nil, huma.Error400BadRequest("registering node", err)
		}

		user, err := b.State.GetUserByName(in.Body.User)
		if err != nil {
			return nil, mapError("looking up user", err)
		}

		node, _, nodeChange, err := b.State.HandleNodeFromAuthPathBy(
			ctx,
			registrationID,
			nil,
			types.UserID(user.ID),
			nil,
			util.RegisterMethodCLI,
		)
		b.Change(nodeChange)

		if err != nil {
			return nil, mapError("registering node", err)
		}

		out := &authRegisterOutput{}
		out.Body.Node = b.nodeFromView(node)

		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "authApprove",
		Method:      http.MethodPost,
		Path:        "/api/v1/auth/approve",
		Summary:     "Approve a pending auth session",
		Tags:        []string{"Auth"},
		Security:    bearerAuth,
	}, func(ctx context.Context, in *authApproveInput) (*authApproveOutput, error) {
		err := answerAuthRequest(ctx, b, in.Body.AuthID, true)
		if err != nil {
			return nil, err
		}

		return &authApproveOutput{}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "authReject",
		Method:      http.MethodPost,
		Path:        "/api/v1/auth/reject",
		Summary:     "Reject a pending auth session",
		Tags:        []string{"Auth"},
		Security:    bearerAuth,
	}, func(ctx context.Context, in *authRejectInput) (*authRejectOutput, error) {
		err := answerAuthRequest(ctx, b, in.Body.AuthID, false)
		if err != nil {
			return nil, err
		}

		return &authRejectOutput{}, nil
	})

	huma.Register(api, requireScope(huma.Operation{
		OperationID: "listPendingRegistrations",
		Method:      http.MethodGet,
		Path:        "/api/v1/auth/pending",
		Summary:     "List pending node registrations",
		Description: "Lists interactive node registrations waiting for an " +
			"administrator to accept or reject them.",
		Tags:     []string{"Auth"},
		Security: bearerAuth,
	}, scope.DevicesCore), func(_ context.Context, _ *listPendingRegistrationsInput) (*listPendingRegistrationsOutput, error) {
		pending := b.State.PendingRegistrations()
		hostnames := make([]string, 0, len(pending))
		for _, p := range pending {
			hostnames = append(hostnames, p.Hostname)
		}

		log.Info().
			Int("count", len(pending)).
			Strs("hostnames", hostnames).
			Msg("serving pending registrations")

		out := &listPendingRegistrationsOutput{}
		out.Body.Registrations = make([]PendingRegistration, 0, len(pending))

		for _, p := range pending {
			tags := p.RequestedTags
			if tags == nil {
				tags = []string{}
			}

			out.Body.Registrations = append(out.Body.Registrations, PendingRegistration{
				AuthID:        p.AuthID.Raw(),
				Hostname:      p.Hostname,
				OS:            p.OS,
				RequestedTags: tags,
				MachineKey:    p.MachineKey,
				NodeKey:       p.NodeKey,
				ExpiresAt:     p.ExpiresAt,
			})
		}

		return out, nil
	})
}

// answerAuthRequest approves or rejects the pending session for auth_id.
// Malformed auth_id is 400, and so is approving a registration: auth
// register makes its node, an empty verdict would tell the client to start
// over. Unknown, timed out or answered already is 404.
func answerAuthRequest(ctx context.Context, b Backend, rawID string, approve bool) error {
	authID, err := types.AuthIDFromString(rawID)
	if err != nil {
		return huma.Error400BadRequest("invalid auth_id", err)
	}

	err = b.State.AnswerAuthRequest(ctx, authID, nil, approve)
	if errors.Is(err, db.ErrNodeNotFoundRegistrationCache) {
		return huma.Error404NotFound("no pending auth session for auth_id")
	}

	if errors.Is(err, state.ErrAuthRequestKind) {
		return huma.Error400BadRequest(
			"auth_id is not an SSH check; register a node with auth register",
		)
	}

	return err
}
