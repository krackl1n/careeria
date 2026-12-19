package app_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	grpcserver "github.com/krackl1n/careeria/grpc/server"
	"github.com/krackl1n/careeria/metrics"
	"github.com/krackl1n/careeria/services/candidate/internal/app"
	"github.com/krackl1n/careeria/services/candidate/internal/config"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	profile "github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	file "github.com/krackl1n/careeria/services/candidate/internal/domain/resumefile"
	upload "github.com/krackl1n/careeria/services/candidate/internal/domain/resumeupload"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	profilehandler "github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/candidateprofile"
	queryhandler "github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/candidatequery"
	inputdto "github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/converter"
	resumehandler "github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/resume"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

type profileStub struct {
	profilehandler.Service
	create func(context.Context, inputdto.ProfileCreateProfile) (*profile.Profile, error)
	update func(context.Context, inputdto.ProfileUpdateProfile) (*profile.Profile, error)
}

func (s *profileStub) CreateProfile(ctx context.Context, actorID uuid.UUID, requestID uuid.UUID, details profile.Presentation) (*profile.Profile, error) {
	in := inputdto.ProfileCreateProfile{
		ActorID:   actorID,
		RequestID: requestID,
		Details:   details,
	}

	return s.create(ctx, in)
}

func (s *profileStub) UpdateProfile(
	ctx context.Context,
	actorID uuid.UUID,
	candidateID uuid.UUID,
	expectedProfileVersion int64,
	fields []profile.PresentationField,
	values profile.Presentation,
) (*profile.Profile, error) {
	in := inputdto.ProfileUpdateProfile{
		ProfileTarget: inputdto.ProfileTarget{
			ActorID:                actorID,
			CandidateID:            candidateID,
			ExpectedProfileVersion: expectedProfileVersion,
		},
		Fields: fields,
		Values: values,
	}

	return s.update(ctx, in)
}

type queryServices interface {
	queryhandler.Service
	resumehandler.DownloadService
}

type queryStub struct {
	queryhandler.Service
	download func(context.Context, uuid.UUID, uuid.UUID) (file.Download, error)
	own      func(context.Context, uuid.UUID) (view.OwnProfile, error)
	list     func(context.Context, uuid.UUID, uuid.UUID, int, *view.Cursor) (view.ResumePage, error)
}

func (s *queryStub) GetResumeDownloadURL(ctx context.Context, actor, id, applicationID uuid.UUID) (file.Download, error) {
	return s.download(ctx, actor, id)
}

func (s *queryStub) GetMyProfile(ctx context.Context, id uuid.UUID) (view.OwnProfile, error) {
	return s.own(ctx, id)
}

func (s *queryStub) ListResumes(ctx context.Context, a, c uuid.UUID, l int, cursor *view.Cursor) (view.ResumePage, error) {
	return s.list(ctx, a, c, l, cursor)
}

type resumeStub struct {
	resumehandler.Service
	begin func(context.Context, inputdto.ResumeBeginResumeUpload) (upload.Upload, error)
}

func (s *resumeStub) BeginResumeUpload(
	ctx context.Context,
	actorID uuid.UUID,
	candidateID uuid.UUID,
	expectedProfileVersion int64,
	operationID uuid.UUID,
	title string,
	language string,
	originalFilename string,
) (upload.Upload, error) {
	in := inputdto.ResumeBeginResumeUpload{
		ResumeTarget: inputdto.ResumeTarget{
			ActorID:                actorID,
			CandidateID:            candidateID,
			ExpectedProfileVersion: expectedProfileVersion,
		},
		OperationID:      operationID,
		Title:            title,
		Language:         language,
		OriginalFilename: originalFilename,
	}

	return s.begin(ctx, in)
}

type clients struct {
	profiles pb.CandidateProfileServiceClient
	resumes  pb.ResumeServiceClient
	queries  pb.CandidateQueryServiceClient
	server   *grpcserver.Server
}

func server(t *testing.T, p profilehandler.Service, r resumehandler.Service, q queryServices, overrides ...config.Config) clients {
	t.Helper()
	m, err := metrics.New(metrics.Config{Namespace: "careeria"})
	if err != nil {
		t.Fatal(err)
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	ph, err := profilehandler.NewHandler(p)
	if err != nil {
		t.Fatal(err)
	}

	rh, err := resumehandler.NewHandler(r, q)
	if err != nil {
		t.Fatal(err)
	}

	qh, err := queryhandler.NewHandler(q)
	if err != nil {
		t.Fatal(err)
	}

	cfg := config.Config{
		GRPCServer: grpcserver.Config{Addr: ":0"},
	}
	s, err := app.NewGRPCServer(cfg, logger, app.Handlers{
		Profile: ph,
		Resume:  rh,
		Query:   qh,
	}, m)
	if err != nil {
		t.Fatal(err)
	}

	listener := bufconn.Listen(1 << 20)
	go func() { _ = s.GRPC().Serve(listener) }()
	t.Cleanup(func() { s.GRPC().Stop(); _ = listener.Close() })
	connection, err := grpc.NewClient("passthrough:///candidate", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = connection.Close() })
	return clients{
		profiles: pb.NewCandidateProfileServiceClient(connection),
		resumes:  pb.NewResumeServiceClient(connection),
		queries:  pb.NewCandidateQueryServiceClient(connection),
		server:   s,
	}
}

func actorContext(id uuid.UUID) context.Context {
	return metadata.NewOutgoingContext(context.Background(), metadata.Pairs("x-principal-sub", id.String()))
}

func checkCode(t *testing.T, err error, want codes.Code) {
	t.Helper()
	if status.Code(err) != want {
		t.Fatalf("got %v; want %v", err, want)
	}
}

func TestGRPCServerRegistration(t *testing.T) {
	c := server(t, &profileStub{}, &resumeStub{}, &queryStub{})
	for _, tc := range []struct {
		name    string
		methods int
	}{
		{
			"careeria.candidate.v1.CandidateProfileService",
			14,
		},
		{
			"careeria.candidate.v1.ResumeService",
			9,
		},
		{
			"careeria.candidate.v1.CandidateQueryService",
			6,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if len(c.server.GRPC().GetServiceInfo()[tc.name].Methods) != tc.methods {
				t.Fatal("RPC registration incomplete")
			}
		})
	}
}

func TestCreateProfileRPC(t *testing.T) {
	for _, tc := range []struct {
		name      string
		change    func(*pb.CreateProfileRequest)
		principal int
		want      codes.Code
	}{
		{name: "valid"},
		{
			name:   "bad UUID",
			change: func(r *pb.CreateProfileRequest) { r.CreateRequestId = "bad" },
			want:   codes.InvalidArgument,
		},
		{
			name:   "zero UUID",
			change: func(r *pb.CreateProfileRequest) { r.CreateRequestId = uuid.Nil.String() },
			want:   codes.InvalidArgument,
		},
		{
			name:   "missing details",
			change: func(r *pb.CreateProfileRequest) { r.Details = nil },
			want:   codes.InvalidArgument,
		},
		{
			name:   "missing name",
			change: func(r *pb.CreateProfileRequest) { r.Details.DisplayName = "" },
			want:   codes.InvalidArgument,
		},
		{
			name:      "missing principal",
			principal: 1,
			want:      codes.Unauthenticated,
		},
		{
			name:      "invalid principal",
			principal: 2,
			want:      codes.Unauthenticated,
		},
		{
			name:      "duplicate principal",
			principal: 3,
			want:      codes.Unauthenticated,
		},
		{
			name: "link limit",
			change: func(r *pb.CreateProfileRequest) {
				for i := 0; i < 11; i++ {
					r.Details.Links = append(r.Details.Links, &pb.ProfileLinkInput{
						Label: "Portfolio",
						Url:   "https://example.com",
					})
				}
			},
			want: codes.InvalidArgument,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := make(chan inputdto.ProfileCreateProfile, 1)
			actor := uuid.New()
			p := &profileStub{create: func(_ context.Context, in inputdto.ProfileCreateProfile) (*profile.Profile, error) {
				calls <- in
				return profile.New(uuid.New(), in.ActorID, in.Details, time.Now())
			}}
			c := server(t, p, &resumeStub{}, &queryStub{})
			req := &pb.CreateProfileRequest{
				CreateRequestId: uuid.NewString(),
				Details:         &pb.ProfileDetailsInput{DisplayName: "Candidate"},
			}
			if tc.change != nil {
				tc.change(req)
			}
			ctx := actorContext(actor)
			switch tc.principal {
			case 1:
				ctx = context.Background()
			case 2:
				ctx = metadata.NewOutgoingContext(context.Background(), metadata.Pairs("x-principal-sub", "bad"))
			case 3:
				ctx = metadata.NewOutgoingContext(context.Background(), metadata.Pairs("x-principal-sub", actor.String(), "x-principal-sub", actor.String()))
			}
			response, err := c.profiles.CreateProfile(ctx, req)
			checkCode(t, err, tc.want)
			if tc.want != codes.OK {
				select {
				case <-calls:
					t.Fatal("invalid request reached service")
				default:
				}
				return
			}
			in := <-calls
			if in.ActorID != actor || in.RequestID.String() != req.CreateRequestId || in.Details.DisplayName != "Candidate" || response.Profile.IdentityId != actor.String() {
				t.Fatal("actor or command mapping failed")
			}
			if err := response.ValidateAll(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestUpdateProfileRPC(t *testing.T) {
	for _, tc := range []struct {
		name     string
		paths    []string
		headline string
		want     codes.Code
	}{
		{
			"set headline",
			[]string{"headline"},
			"Engineer",
			codes.OK,
		},
		{
			"clear headline",
			[]string{"headline"},
			"",
			codes.OK,
		},
		{
			"empty mask",
			nil,
			"",
			codes.InvalidArgument,
		},
		{
			"identity field",
			[]string{"identity_id"},
			"",
			codes.InvalidArgument,
		},
		{
			"nested field",
			[]string{"details.headline"},
			"",
			codes.InvalidArgument,
		},
		{
			"duplicate path",
			[]string{
				"headline",
				"headline",
			},
			"",
			codes.InvalidArgument,
		},
		{
			"clear required name",
			[]string{"display_name"},
			"",
			codes.InvalidArgument,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := make(chan inputdto.ProfileUpdateProfile, 1)
			actor, id := uuid.New(), uuid.New()
			p := &profileStub{update: func(_ context.Context, in inputdto.ProfileUpdateProfile) (*profile.Profile, error) {
				calls <- in
				return profile.New(id, in.ActorID, profile.Presentation{DisplayName: "Preserved"}, time.Now())
			}}
			c := server(t, p, &resumeStub{}, &queryStub{})
			req := &pb.UpdateProfileRequest{
				CandidateId:     id.String(),
				ExpectedVersion: 7,
				UpdateMask:      &fieldmaskpb.FieldMask{Paths: tc.paths},
				Details:         &pb.ProfileDetailsUpdate{Headline: &tc.headline},
			}
			response, err := c.profiles.UpdateProfile(actorContext(actor), req)
			checkCode(t, err, tc.want)
			if tc.want != codes.OK {
				select {
				case <-calls:
					t.Fatal("invalid mask reached service")
				default:
				}
				return
			}
			in := <-calls
			if len(in.Fields) != 1 || in.Fields[0] != profile.HeadlineField || in.Values.Headline != tc.headline || in.ExpectedProfileVersion != 7 {
				t.Fatal("partial update mapping failed")
			}
			if err := response.ValidateAll(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestGetMyProfileErrors(t *testing.T) {
	cases := []struct {
		name string
		err  error
		code codes.Code
	}{
		{
			"invalid",
			domain.ErrInvalid,
			codes.InvalidArgument,
		},
		{
			"missing",
			domain.ErrNotFound,
			codes.NotFound,
		},
		{
			"version",
			domain.ErrConflict,
			codes.Aborted,
		},
		{
			"idempotency",
			domain.ErrIdempotencyConflict,
			codes.AlreadyExists,
		},
		{
			"state",
			domain.ErrState,
			codes.FailedPrecondition,
		},
		{
			"dependency",
			errors.Join(domain.ErrDependency, errors.New("private address and secret")),
			codes.Unavailable,
		},
		{
			"canceled",
			context.Canceled,
			codes.Canceled,
		},
		{
			"deadline",
			context.DeadlineExceeded,
			codes.DeadlineExceeded,
		},
		{
			"unknown",
			errors.New("private database details"),
			codes.Internal,
		},
		{
			"panic",
			nil,
			codes.Internal,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			q := &queryStub{own: func(context.Context, uuid.UUID) (view.OwnProfile, error) {
				if tc.name == "panic" {
					panic("private panic detail")
				}

				return view.OwnProfile{}, fmt.Errorf("service failed: %w", tc.err)
			}}
			c := server(t, &profileStub{}, &resumeStub{}, q)
			_, err := c.queries.GetMyProfile(actorContext(uuid.New()), &pb.GetMyProfileRequest{})
			checkCode(t, err, tc.code)
			if strings.Contains(status.Convert(err).Message(), "private") {
				t.Fatal("internal error details exposed")
			}
		})
	}
}

func TestBeginResumeUploadRPC(t *testing.T) {
	for _, tc := range []struct {
		name     string
		filename string
		want     codes.Code
	}{
		{
			"valid",
			"cv.pdf",
			codes.OK,
		},
		{
			"missing filename",
			"",
			codes.InvalidArgument,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := make(chan inputdto.ResumeBeginResumeUpload, 1)
			actor, candidate := uuid.New(), uuid.New()
			r := &resumeStub{begin: func(_ context.Context, in inputdto.ResumeBeginResumeUpload) (upload.Upload, error) {
				calls <- in
				now := time.Now()
				res, err := resume.New(uuid.New(), candidate, in.Title, in.Language, now)
				if err != nil {
					return upload.Upload{}, err
				}
				v, err := resumeversion.New(uuid.New(), res.ID, in.OperationID, 1, "hash", in.OriginalFilename, now)
				return upload.Upload{
					Resume:         res,
					Version:        v,
					ProfileVersion: in.ExpectedProfileVersion + 1,
				}, err
			}}
			c := server(t, &profileStub{}, r, &queryStub{})
			req := &pb.BeginResumeUploadRequest{
				CandidateId:            candidate.String(),
				ExpectedProfileVersion: 9,
				OperationId:            uuid.NewString(),
				Title:                  "CV",
				Language:               "en",
				OriginalFilename:       tc.filename,
			}
			resp, err := c.resumes.BeginResumeUpload(actorContext(actor), req)
			checkCode(t, err, tc.want)
			if tc.want != codes.OK {
				select {
				case <-calls:
					t.Fatal("invalid upload reached service")
				default:
				}
				return
			}
			in := <-calls
			if in.ActorID != actor || in.CandidateID != candidate || in.ExpectedProfileVersion != 9 || in.OperationID.String() != req.OperationId || resp.ProfileVersion != 10 {
				t.Fatal("upload command mapping failed")
			}
			if err := resp.ValidateAll(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestListResumesRPC(t *testing.T) {
	type input struct {
		actor    uuid.UUID
		resource uuid.UUID
		limit    int
		cursor   *view.Cursor
	}
	for _, tc := range []struct {
		name            string
		limit           int32
		token           bool
		foreignActor    bool
		foreignResource bool
		want            codes.Code
	}{
		{name: "default limit"},
		{
			name:  "explicit limit",
			limit: 2,
		},
		{
			name:  "cursor",
			token: true,
		},
		{
			name:         "foreign actor",
			token:        true,
			foreignActor: true,
			want:         codes.InvalidArgument,
		},
		{
			name:            "foreign resource",
			token:           true,
			foreignResource: true,
			want:            codes.InvalidArgument,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := make(chan input, 2)
			actor, candidate := uuid.New(), uuid.New()
			next := &view.Cursor{
				CreatedAt: time.Now().UTC(),
				ID:        uuid.New(),
			}
			q := &queryStub{list: func(_ context.Context, a, c uuid.UUID, l int, cursor *view.Cursor) (view.ResumePage, error) {
				calls <- input{
					a,
					c,
					l,
					cursor,
				}
				return view.ResumePage{Next: next}, nil
			}}
			c := server(t, &profileStub{}, &resumeStub{}, q)
			req := &pb.ListResumesRequest{
				CandidateId: candidate.String(),
				PageSize:    tc.limit,
			}
			if tc.token {
				first, err := c.queries.ListResumes(actorContext(actor), req)
				if err != nil {
					t.Fatal(err)
				}
				<-calls
				req.PageToken = first.NextPageToken
			}
			if tc.foreignActor {
				actor = uuid.New()
			}
			if tc.foreignResource {
				req.CandidateId = uuid.NewString()
			}
			out, err := c.queries.ListResumes(actorContext(actor), req)
			checkCode(t, err, tc.want)
			if tc.want != codes.OK {
				select {
				case <-calls:
					t.Fatal("foreign cursor reached service")
				default:
				}
				return
			}
			in := <-calls
			limit := 20
			if tc.limit != 0 {
				limit = int(tc.limit)
			}
			if in.limit != limit || in.actor != actor || in.resource != candidate || out.NextPageToken == "" {
				t.Fatal("page mapping failed")
			}
			if tc.token && (in.cursor == nil || in.cursor.ID != next.ID || !in.cursor.CreatedAt.Equal(next.CreatedAt)) {
				t.Fatal("cursor round trip failed")
			}
		})
	}
}

func TestListResumeVersionsRPC(t *testing.T) {
	for _, tc := range []struct {
		name    string
		foreign bool
	}{
		{
			"malformed token",
			false,
		},
		{
			"foreign query token",
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			actor, candidate := uuid.New(), uuid.New()
			q := &queryStub{list: func(context.Context, uuid.UUID, uuid.UUID, int, *view.Cursor) (view.ResumePage, error) {
				return view.ResumePage{Next: &view.Cursor{
					ID:        uuid.New(),
					CreatedAt: time.Now(),
				}}, nil
			}}
			c := server(t, &profileStub{}, &resumeStub{}, q)
			token := "!"
			if tc.foreign {
				page, err := c.queries.ListResumes(actorContext(actor), &pb.ListResumesRequest{CandidateId: candidate.String()})
				if err != nil {
					t.Fatal(err)
				}
				token = page.NextPageToken
			}
			_, err := c.queries.ListResumeVersions(actorContext(actor), &pb.ListResumeVersionsRequest{
				ResumeId:  candidate.String(),
				PageToken: token,
			})
			checkCode(t, err, codes.InvalidArgument)
		})
	}
}

func TestSetPrimaryResumeRPC(t *testing.T) {
	for _, tc := range []struct {
		name     string
		selected bool
	}{
		{
			"missing referenced versions",
			true,
		},
		{
			"versions without selection",
			false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := server(t, &profileStub{}, &resumeStub{}, &queryStub{})
			id := uuid.NewString()
			version := int64(1)
			req := &pb.SetPrimaryResumeRequest{
				CandidateId:            uuid.NewString(),
				ExpectedProfileVersion: 1,
				ExpectedVersion:        1,
			}
			if tc.selected {
				req.ResumeId = &id
			} else {
				req.ExpectedResumeVersion = &version
			}
			_, err := c.resumes.SetPrimaryResume(actorContext(uuid.New()), req)
			checkCode(t, err, codes.InvalidArgument)
		})
	}
}

func TestGetResumeDownloadURLRPC(t *testing.T) {
	for _, tc := range []struct {
		name string
		id   string
		want codes.Code
	}{
		{name: "valid"},
		{
			name: "malformed ID",
			id:   "bad",
			want: codes.InvalidArgument,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			actor, version := uuid.New(), uuid.New()
			calls := make(chan bool, 1)
			expires := time.Now().UTC().Truncate(time.Microsecond).Add(time.Minute)
			q := &queryStub{download: func(_ context.Context, a, v uuid.UUID) (file.Download, error) {
				calls <- a == actor && v == version
				return file.Download{
					URL:       "https://files.example/resume",
					ExpiresAt: expires,
				}, nil
			}}
			c := server(t, &profileStub{}, &resumeStub{}, q)
			id := version.String()
			if tc.id != "" {
				id = tc.id
			}
			out, err := c.resumes.GetResumeDownloadURL(actorContext(actor), &pb.GetResumeDownloadURLRequest{ResumeVersionId: id})
			checkCode(t, err, tc.want)
			if tc.want != codes.OK {
				select {
				case <-calls:
					t.Fatal("invalid request reached query")
				default:
				}
				return
			}
			if !<-calls || out.Url != "https://files.example/resume" || !out.ExpiresAt.AsTime().Equal(expires) {
				t.Fatal("download query mapping failed")
			}
		})
	}
}
