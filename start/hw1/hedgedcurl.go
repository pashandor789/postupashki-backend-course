package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

var timeoutVal int

func init() {
	const (
		defaultTimeout = 15
		usage          = "set timeout for request"
	)
	flag.IntVar(&timeoutVal, "timeout", defaultTimeout, usage)
	flag.IntVar(&timeoutVal, "t", defaultTimeout, usage)
}

type Response struct {
	Proto  string
	Status string
	Header http.Header
	Body   string
}

func (r *Response) ReadResponse(resp *http.Response) error {
	r.Proto = resp.Proto
	r.Status = resp.Status
	r.Header = resp.Header

	body, err := io.ReadAll(resp.Body)

	if err != nil {
		return err
	}

	r.Body = string(body)

	return nil
}

func renderUrl(url string) string {
	toCheck := strings.ToLower(url)
	if strings.HasPrefix(toCheck, "https://") ||
		strings.HasPrefix(toCheck, "http://") {
		return url
	}
	return "https://" + url
}

func renderResponse(w io.Writer, resp *Response) error {
	_, err := fmt.Fprintf(w, "%s %s\r\n", resp.Proto, resp.Status)
	if err != nil {
		return err
	}
	err = resp.Header.Write(w)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "\r\n%s", resp.Body)
	return err

}

func getWrapper(ctx context.Context, client *http.Client, url string, resCh chan<- *Response) error {
	req, err := http.NewRequestWithContext(ctx, "GET", renderUrl(url), nil)

	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	var result Response

	err = result.ReadResponse(resp)
	if err != nil {
		return err
	}

	select {
	case <-ctx.Done():
		return ctx.Err()

	case resCh <- &result:
		return nil
	}

}

func processUrls(ctx context.Context, client *http.Client, urls []string) (*Response, error) {

	resCh := make(chan *Response)
	errCh := make(chan error)

	for _, url := range urls {
		go func() {
			if err := getWrapper(ctx, client, url, resCh); err != nil {
				select {
				case errCh <- fmt.Errorf("request to %s returned: %w", url, err):
					return

				case <-ctx.Done():
					return
				}
			}
		}()
	}

	for range len(urls) {
		select {
		case resp := <-resCh:
			return resp, nil

		case <-ctx.Done():
			return nil, ctx.Err()

		case err := <-errCh:
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			fmt.Fprintln(os.Stderr, err)
		}
	}
	return nil, errors.New("all requests executed with error")
}

func startClient(ctx context.Context, urls []string, timeout int) (*Response, error) {
	ctxWithTimeout, cancel := context.WithTimeout(ctx, time.Duration(timeout)*time.Second)

	defer cancel()

	client := http.Client{}

	if len(urls) == 0 {
		return nil, errors.New("empty url arguments")
	}

	resp, err := processUrls(ctxWithTimeout, &client, urls)

	return resp, err

}

func main() {

	flag.Parse()
	urls := flag.Args()

	ctx := context.Background()
	result, err := startClient(ctx, urls, timeoutVal)

	if errors.Is(err, context.DeadlineExceeded) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(228)
	} else if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	err = renderResponse(os.Stdout, result)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
