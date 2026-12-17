package app

import (
	bindinghandler "github.com/krackl1n/careeria/services/file/internal/transport/grpc/filebinding"
	uploadhandler "github.com/krackl1n/careeria/services/file/internal/transport/grpc/fileupload"
)

func (a *App) UploadHandler() (*uploadhandler.Handler, error) {
	if a.uploadHandler != nil {
		return a.uploadHandler, nil
	}
	s, err := a.Upload()
	if err != nil {
		return nil, err
	}
	h, err := uploadhandler.NewHandler(s, a.callers)
	if err != nil {
		return nil, err
	}
	a.uploadHandler = h
	return h, nil
}

func (a *App) BindingHandler() (*bindinghandler.Handler, error) {
	if a.bindingHandler != nil {
		return a.bindingHandler, nil
	}
	s, err := a.Binding()
	if err != nil {
		return nil, err
	}
	h, err := bindinghandler.NewHandler(s, a.callers)
	if err != nil {
		return nil, err
	}
	a.bindingHandler = h
	return h, nil
}
