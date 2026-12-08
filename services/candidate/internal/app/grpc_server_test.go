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

func (s *queryStub) GetResumeDownloadURL(ctx context.Context, actor, id uuid.UUID) (file.Download, error) {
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

func TestGeneratedValidationAndPrincipal(t *testing.T) {
	calls := make(chan inputdto.ProfileCreateProfile, 10)
	actor := uuid.New()
	p := &profileStub{create: func(_ context.Context, in inputdto.ProfileCreateProfile) (*profile.Profile, error) {
		calls <- in
		return profile.New(uuid.New(), in.ActorID, in.Details, time.Now())
	}}
	c := server(t, p, &resumeStub{}, &queryStub{})
	valid := func() *pb.CreateProfileRequest {
		return &pb.CreateProfileRequest{
			CreateRequestId: uuid.NewString(),
			Details:         &pb.ProfileDetailsInput{DisplayName: "Candidate"},
		}
	}
	for _, tc := range []struct {
		name   string
		mutate func(*pb.CreateProfileRequest)
	}{{"bad UUID", func(r *pb.CreateProfileRequest) { r.CreateRequestId = "bad" }}, {"missing details", func(r *pb.CreateProfileRequest) { r.Details = nil }}, {"missing name", func(r *pb.CreateProfileRequest) { r.Details.DisplayName = "" }}, {"zero UUID", func(r *pb.CreateProfileRequest) { r.CreateRequestId = uuid.Nil.String() }}} {
		t.Run(tc.name, func(t *testing.T) {
			req := valid()
			tc.mutate(req)
			_, err := c.profiles.CreateProfile(actorContext(actor), req)
			checkCode(t, err, codes.InvalidArgument)
		})
	}

	for _, ctx := range []context.Context{context.Background(), metadata.NewOutgoingContext(context.Background(), metadata.Pairs("x-principal-sub", "bad")), metadata.NewOutgoingContext(context.Background(), metadata.Pairs("x-principal-sub", actor.String(), "x-principal-sub", actor.String()))} {
		_, err := c.profiles.CreateProfile(ctx, valid())
		checkCode(t, err, codes.Unauthenticated)
	}

	select {
	case <-calls:
		t.Fatal("invalid request reached service")
	default:
	}
	request := valid()
	response, err := c.profiles.CreateProfile(actorContext(actor), request)
	if err != nil {
		t.Fatal(err)
	}

	input := <-calls
	if input.ActorID != actor || input.RequestID.String() != request.CreateRequestId || input.Details.DisplayName != "Candidate" {
		t.Fatal("wrong command mapping")
	}

	if err := response.ValidateAll(); err != nil {
		t.Fatal(err)
	}

	if response.Profile.IdentityId != actor.String() {
		t.Fatal("actor was not taken from gateway metadata")
	}

	services := c.server.GRPC().GetServiceInfo()
	for name, count := range map[string]int{
		"careeria.candidate.v1.CandidateProfileService": 14,
		"careeria.candidate.v1.ResumeService":           9,
		"careeria.candidate.v1.CandidateQueryService":   6,
	} {
		if len(services[name].Methods) != count {
			t.Fatalf("service %s missing RPCs", name)
		}
	}
}

func TestPartialUpdateThroughInterceptors(t *testing.T) {
	calls := make(chan inputdto.ProfileUpdateProfile, 10)
	actor := uuid.New()
	id := uuid.New()
	p := &profileStub{update: func(_ context.Context, in inputdto.ProfileUpdateProfile) (*profile.Profile, error) {
		calls <- in
		return profile.New(id, in.ActorID, profile.Presentation{DisplayName: "Preserved"}, time.Now())
	}}
	c := server(t, p, &resumeStub{}, &queryStub{})
	headline := "Engineer"
	req := &pb.UpdateProfileRequest{
		CandidateId:     id.String(),
		ExpectedVersion: 7,
		UpdateMask:      &fieldmaskpb.FieldMask{Paths: []string{"headline"}},
		Details:         &pb.ProfileDetailsUpdate{Headline: &headline},
	}
	response, err := c.profiles.UpdateProfile(actorContext(actor), req)
	if err != nil {
		t.Fatal(err)
	}

	input := <-calls
	if len(input.Fields) != 1 || input.Fields[0] != profile.HeadlineField || input.Values.Headline != headline || input.ExpectedProfileVersion != 7 {
		t.Fatal("partial update overwrote omitted fields")
	}

	if err := response.ValidateAll(); err != nil {
		t.Fatal(err)
	}

	req.Details = &pb.ProfileDetailsUpdate{}
	_, err = c.profiles.UpdateProfile(actorContext(actor), req)
	if err != nil {
		t.Fatal(err)
	}

	input = <-calls
	if len(input.Fields) != 1 || input.Fields[0] != profile.HeadlineField || input.Values.Headline != "" {
		t.Fatal("explicit clearing lost")
	}

	for _, paths := range [][]string{
		{},
		{"identity_id"},
		{"details.headline"},
		{"headline", "headline"},
		{"display_name"},
	} {
		req.UpdateMask.Paths = paths
		_, err := c.profiles.UpdateProfile(actorContext(actor), req)
		checkCode(t, err, codes.InvalidArgument)
	}

	select {
	case <-calls:
		t.Fatal("invalid mask reached service")
	default:
	}
}

func TestDomainErrorsAndPanicRecovery(t *testing.T) {
	cases := []struct {
		name string
		err  error
		code codes.Code
	}{
		{"invalid", domain.ErrInvalid, codes.InvalidArgument},
		{"missing", domain.ErrNotFound, codes.NotFound},
		{"version", domain.ErrConflict, codes.Aborted},
		{"idempotency", domain.ErrIdempotencyConflict, codes.AlreadyExists},
		{"state", domain.ErrState, codes.FailedPrecondition},
		{"dependency", errors.Join(domain.ErrDependency, errors.New("private address and secret")), codes.Unavailable},
		{"canceled", context.Canceled, codes.Canceled},
		{"deadline", context.DeadlineExceeded, codes.DeadlineExceeded},
		{"unknown", errors.New("private database details"), codes.Internal},
		{"panic", nil, codes.Internal},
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

func TestResumeRouting(t *testing.T) {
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
		OriginalFilename:       "cv.pdf",
	}
	resp, err := c.resumes.BeginResumeUpload(actorContext(actor), req)
	if err != nil {
		t.Fatal(err)
	}

	in := <-calls
	if in.ActorID != actor || in.CandidateID != candidate || in.ExpectedProfileVersion != 9 || in.OperationID.String() != req.OperationId || resp.ProfileVersion != 10 {
		t.Fatal("resume command mapping failed")
	}

	if err := resp.ValidateAll(); err != nil {
		t.Fatal(err)
	}
}

func TestPagingScopeAndDefaultLimit(t *testing.T) {
	type input struct {
		actor    uuid.UUID
		resource uuid.UUID
		limit    int
		cursor   *view.Cursor
	}
	calls := make(chan input, 10)
	actor, candidate := uuid.New(), uuid.New()
	next := &view.Cursor{
		CreatedAt: time.Now().UTC(),
		ID:        uuid.New(),
	}
	q := &queryStub{list: func(_ context.Context, a, c uuid.UUID, l int, cursor *view.Cursor) (view.ResumePage, error) {
		calls <- input{a, c, l, cursor}
		return view.ResumePage{Next: next}, nil
	}}
	c := server(t, &profileStub{}, &resumeStub{}, q)
	req := &pb.ListResumesRequest{CandidateId: candidate.String()}
	first, err := c.queries.ListResumes(actorContext(actor), req)
	if err != nil {
		t.Fatal(err)
	}

	in := <-calls
	if in.limit != 20 || in.cursor != nil || in.actor != actor || in.resource != candidate {
		t.Fatal("default page mapping failed")
	}

	if first.NextPageToken == "" {
		t.Fatal("missing page token")
	}

	req.PageToken = first.NextPageToken
	_, err = c.queries.ListResumes(actorContext(actor), req)
	if err != nil {
		t.Fatal(err)
	}

	in = <-calls
	if in.cursor == nil || in.cursor.ID != next.ID || !in.cursor.CreatedAt.Equal(next.CreatedAt) {
		t.Fatal("cursor round trip failed")
	}

	_, err = c.queries.ListResumes(actorContext(uuid.New()), req)
	checkCode(t, err, codes.InvalidArgument)
	req.CandidateId = uuid.NewString()
	_, err = c.queries.ListResumes(actorContext(actor), req)
	checkCode(t, err, codes.InvalidArgument)
	_, err = c.queries.ListResumeVersions(actorContext(actor), &pb.ListResumeVersionsRequest{
		ResumeId:  candidate.String(),
		PageToken: first.NextPageToken,
	})
	checkCode(t, err, codes.InvalidArgument)
	select {
	case <-calls:
		t.Fatal("mismatched cursor reached service")
	default:
	}
}

func TestPrimarySelectionRequiresReferencedVersions(t *testing.T) {
	c := server(t, &profileStub{}, &resumeStub{}, &queryStub{})
	resumeID := uuid.NewString()
	version := int64(1)
	requests := []*pb.SetPrimaryResumeRequest{
		{
			CandidateId:            uuid.NewString(),
			ExpectedProfileVersion: 1,
			ExpectedVersion:        1,
			ResumeId:               &resumeID,
		},
		{
			CandidateId:            uuid.NewString(),
			ExpectedProfileVersion: 1,
			ExpectedVersion:        1,
			ExpectedResumeVersion:  &version,
		},
	}
	for _, req := range requests {
		_, err := c.resumes.SetPrimaryResume(actorContext(uuid.New()), req)
		checkCode(t, err, codes.InvalidArgument)
	}
}

func TestProtobufCollectionLimitStopsBeforeService(t *testing.T) {
	called := false
	p := &profileStub{create: func(_ context.Context, in inputdto.ProfileCreateProfile) (*profile.Profile, error) {
		called = true
		return profile.New(uuid.New(), in.ActorID, in.Details, time.Now())
	}}
	clients := server(t, p, &resumeStub{}, &queryStub{}, config.Config{})
	request := &pb.CreateProfileRequest{
		CreateRequestId: uuid.NewString(),
		Details: &pb.ProfileDetailsInput{
			DisplayName: "Candidate",
			Links: []*pb.ProfileLinkInput{
				{
					Label: "Portfolio",
					Url:   "https://portfolio.example",
				},
				{
					Label: "Blog",
					Url:   "https://blog.example",
				},
			},
		},
	}
	for len(request.Details.Links) <= 10 {
		request.Details.Links = append(request.Details.Links, request.Details.Links[0])
	}
	ctx := actorContext(uuid.New())
	_, err := clients.profiles.CreateProfile(ctx, request)
	checkCode(t, err, codes.InvalidArgument)
	if called {
		t.Fatal("over-limit request reached service")
	}
	request.Details.Links = request.Details.Links[:1]
	_, err = clients.profiles.CreateProfile(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("valid request did not reach service")
	}
}

func TestResumeDownloadURLRoutesToReadService(t *testing.T) {
	actor, version := uuid.New(), uuid.New()
	calls := make(chan bool, 1)
	expires := time.Now().UTC().Truncate(time.Microsecond).Add(time.Minute)
	query := &queryStub{download: func(_ context.Context, receivedActor, receivedVersion uuid.UUID) (file.Download, error) {
		calls <- receivedActor == actor && receivedVersion == version
		return file.Download{
			URL:       "https://files.example/resume",
			ExpiresAt: expires,
		}, nil
	}}
	clients := server(t, &profileStub{}, &resumeStub{}, query)
	response, err := clients.resumes.GetResumeDownloadURL(actorContext(actor), &pb.GetResumeDownloadURLRequest{ResumeVersionId: version.String()})
	if err != nil {
		t.Fatal(err)
	}
	if !<-calls || response.Url != "https://files.example/resume" || !response.ExpiresAt.AsTime().Equal(expires) {
		t.Fatal("download URL RPC was not mapped to its read service")
	}
}
