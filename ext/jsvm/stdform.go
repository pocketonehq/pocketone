package jsvm

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/textproto"
	"reflect"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/tools/filesystem"
)

// formBody is a FormData (std/internal/formdata.js) as Go sends it, for $http.send and fetch. A PocketBase file
// ($filesystem.fileFromPath) is read from where it is when the request is sent; it never passes through the JS memory.
type formBody struct {
	parts    []formPart
	boundary string
}

type formPart struct {
	header string
	data   []byte
	file   *filesystem.File
}

func newFormBody() *formBody {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	return &formBody{boundary: "----PocketOneFormBoundary" + hex.EncodeToString(b)[:24]}
}

func (f *formBody) contentType() string { return "multipart/form-data; boundary=" + f.boundary }

var formEscaper = strings.NewReplacer("\r", "%0D", "\n", "%0A", `"`, "%22")

// crlf: a form's names and text values have CRLF line ends.
func crlf(s string) string {
	if !strings.ContainsAny(s, "\r\n") {
		return s
	}
	return strings.ReplaceAll(strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(s), "\n", "\r\n")
}

func (f *formBody) add(name string, data []byte, file *filesystem.File, isFile bool, filename, contentType string) {
	h := "--" + f.boundary + "\r\nContent-Disposition: form-data; name=\"" + formEscaper.Replace(crlf(name)) + `"`
	if isFile {
		if contentType == "" {
			contentType = "application/octet-stream"
		}
		h += `; filename="` + formEscaper.Replace(filename) + "\"\r\nContent-Type: " + formEscaper.Replace(contentType)
	}
	f.parts = append(f.parts, formPart{header: h + "\r\n\r\n", data: data, file: file})
}

// size is the encoded length.
func (f *formBody) size() int64 {
	n := int64(len(f.boundary) + 6)
	for _, p := range f.parts {
		n += int64(len(p.header)+2) + int64(len(p.data))
		if p.file != nil {
			n += p.file.Size
		}
	}
	return n
}

func (f *formBody) open() io.ReadCloser {
	rs := make([]io.Reader, 0, 3*len(f.parts)+1)
	var files formFiles
	for _, p := range f.parts {
		rs = append(rs, strings.NewReader(p.header))
		if p.file != nil {
			ff := &formFile{f: p.file}
			files = append(files, ff)
			rs = append(rs, ff)
		} else {
			rs = append(rs, bytes.NewReader(p.data))
		}
		rs = append(rs, strings.NewReader("\r\n"))
	}
	rs = append(rs, strings.NewReader("--"+f.boundary+"--\r\n"))
	return struct {
		io.Reader
		io.Closer
	}{io.MultiReader(rs...), files}
}

// formFile opens its file when it's read, so a form of many files holds one open at a time.
type formFile struct {
	f    *filesystem.File
	open io.ReadSeekCloser
	left int64
	done bool
}

type formFiles []*formFile

func (fs formFiles) Close() error {
	for _, f := range fs {
		f.close()
	}
	return nil
}

func (f *formFile) close() {
	f.done = true
	if f.open != nil {
		_ = f.open.Close()
		f.open = nil
	}
}

func (f *formFile) Read(b []byte) (int, error) {
	if f.done {
		return 0, io.EOF
	}
	if f.open == nil {
		if f.f.Reader == nil {
			return 0, fmt.Errorf("FormData: the file %q has no content", f.f.OriginalName)
		}
		r, err := f.f.Reader.Open()
		if err != nil {
			return 0, err
		}
		f.open, f.left = r, f.f.Size
	}
	if f.left == 0 { // the length was announced: no more than that, also if the file has grown
		f.close()
		return 0, io.EOF
	}
	if int64(len(b)) > f.left {
		b = b[:f.left]
	}
	n, err := f.open.Read(b)
	f.left -= int64(n)
	if err == io.EOF {
		left := f.left
		f.close()
		if left > 0 {
			return n, io.ErrUnexpectedEOF
		}
	}
	return n, err
}

func (c *call) form(i int) (*formBody, error) {
	if v, ok := c.goValue(i); ok {
		if f, ok := v.Interface().(*formBody); ok {
			return f, nil
		}
	}
	return nil, errors.New("not a form")
}

func goFile(v reflect.Value) (*filesystem.File, bool) {
	f, ok := v.Interface().(*filesystem.File)
	return f, ok && f != nil
}

func init() {
	stdNatives["formNew"] = func(c *call) (any, error) { return newFormBody(), nil }
	stdNatives["formAdd"] = func(c *call) (any, error) { // (form, name, value[, filename, type]): value a string, bytes or a PocketBase file
		f, err := c.form(0)
		if err != nil {
			return nil, err
		}
		if v, ok := c.goValue(2); ok {
			if file, ok := goFile(v); ok {
				name := file.OriginalName
				if c.truthy(3) {
					name = c.str(3)
				}
				f.add(c.str(1), nil, file, true, name, "")
				return nil, nil
			}
		}
		if b, free, err := c.view(2); err == nil {
			defer free()
			f.add(c.str(1), bytes.Clone(b), nil, true, c.str(3), c.str(4))
			return nil, nil
		}
		f.add(c.str(1), []byte(crlf(c.str(2))), nil, false, "", "")
		return nil, nil
	}
	stdNatives["formType"] = func(c *call) (any, error) {
		f, err := c.form(0)
		if err != nil {
			return nil, err
		}
		return f.contentType(), nil
	}
	stdNatives["formBytes"] = func(c *call) (any, error) {
		f, err := c.form(0)
		if err != nil {
			return nil, err
		}
		if n := f.size(); n > c.vm.cfg.MemoryLimit {
			return nil, fmt.Errorf("out of memory: this form is %d bytes, over the app's JS memory limit of %d", n, c.vm.cfg.MemoryLimit)
		}
		r := f.open()
		defer r.Close()
		b, err := io.ReadAll(r)
		if err != nil {
			return nil, err
		}
		return c.vm.newArrayBuffer(b), nil
	}
	stdNatives["isGoFile"] = func(c *call) (any, error) {
		v, ok := c.goValue(0)
		if ok {
			_, ok = goFile(v)
		}
		return ok, nil
	}
	// formParse reads a multipart body: [name, filename or null, type, ArrayBuffer, ...]
	stdNatives["formParse"] = func(c *call) (any, error) {
		b, free, err := c.view(0)
		if err != nil {
			return nil, err
		}
		defer free()
		_, params, err := mime.ParseMediaType(c.str(1))
		if err != nil || params["boundary"] == "" {
			return nil, errors.New("the Content-Type has no boundary")
		}
		r := multipart.NewReader(bytes.NewReader(b), params["boundary"])
		out := C.avm_new_array(c.vm.ctx)
		n := uint32(0)
		push := func(v JSValue) {
			C.avm_array_push(c.vm.ctx, out, n, v)
			n++
		}
		for {
			p, err := r.NextRawPart()
			if err == io.EOF {
				return out, nil
			}
			var data []byte
			if err == nil {
				data, err = io.ReadAll(p)
			}
			if err != nil {
				c.vm.free_(out)
				return nil, err
			}
			name, filename, isFile := partNames(p.Header)
			push(c.vm.jsString(name))
			if isFile {
				push(c.vm.jsString(filename))
			} else {
				push(C.avm_null())
			}
			push(c.vm.jsString(p.Header.Get("Content-Type")))
			push(c.vm.newArrayBuffer(data))
		}
	}
	// formHook takes the function that turns a JS FormData into a formBody, for $http.send
	stdNatives["formHook"] = func(c *call) (any, error) {
		c.vm.formData = c.vm.ref(c.args[0])
		return nil, nil
	}
}

func partNames(h textproto.MIMEHeader) (name, filename string, isFile bool) {
	_, p, err := mime.ParseMediaType(h.Get("Content-Disposition"))
	if err != nil {
		return "", "", false
	}
	un := strings.NewReplacer("%0D", "\r", "%0A", "\n", "%22", `"`)
	filename, isFile = p["filename"]
	return un.Replace(p["name"]), un.Replace(filename), isFile
}

// sendParams is $http.send's argument: like any object, except that a FormData body becomes a formBody.
type sendParams map[string]any

var sendParamsType = reflect.TypeFor[sendParams]()

func (vm *VM) toSendParams(v JSValue) (reflect.Value, error) {
	var form *formBody
	if vm.formData != nil { // else there can't be one
		cs := C.CString("body")
		body := C.avm_get_str(vm.ctx, v, cs)
		C.free(cs)
		if C.avm_is_exception(body) != 0 {
			return reflect.Value{}, vm.exception()
		}
		r := C.avm_call(vm.ctx, vm.formData.v, C.avm_undefined(), 1, &body)
		vm.free_(body)
		if C.avm_is_exception(r) != 0 {
			return reflect.Value{}, vm.exception()
		}
		if h := C.avm_handle_of(vm.a, r); h != 0 {
			form, _ = vm.handles[h].v.Interface().(*formBody)
		}
		vm.free_(r)
	}
	m, err := vm.fromJS(v, anyMapType)
	if err != nil || !m.IsValid() || m.IsNil() {
		return reflect.Zero(sendParamsType), err
	}
	if form != nil {
		m.SetMapIndex(reflect.ValueOf("body"), reflect.ValueOf(form))
	}
	return m.Convert(sendParamsType), nil
}

func (vm *VM) jsString(s string) JSValue {
	v, _ := vm.toJS(reflect.ValueOf(s))
	return v
}
