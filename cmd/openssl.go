package cmd

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/premisan/kubectl-net/pkg/k8s"
)

const opensslUsage = "kubectl net openssl [GLOBAL_FLAGS...] [POD_NAME] [OPENSSL_COMMAND_AND_ARGS...]"

type opensslOptions struct {
	flags       commonFlags
	podName     string
	opensslArgs []string
}

var opensslCmd = &cobra.Command{
	Use:   "openssl [GLOBAL_FLAGS...] [POD_NAME] [OPENSSL_COMMAND_AND_ARGS...]",
	Short: "Execute openssl for TLS/SSL connection testing and certificate verification inside a target pod",
	Long: `Execute openssl from inside a Kubernetes pod using an Ephemeral Debug Container
(default image: nicolaka/netshoot:latest) sharing the target pod's network namespace.
Useful for testing TLS/SSL handshakes (s_client), inspecting server certificate chains,
verifying SNI/cipher suites/TLS versions, and validating STARTTLS endpoints.

All kubectl-net flags (-n, -c, --image, --context, --kubeconfig, -v) must be placed
BEFORE POD_NAME. Everything AFTER POD_NAME is passed verbatim to openssl.

Interactive sessions automatically allocate a TTY; piped or redirected I/O (such as
'echo | kubectl net openssl ...' or piping to a local 'openssl x509') automatically
switches to non-TTY mode with separated stdout/stderr.`,
	Example: `  # Test TLS connection and inspect server certificate:
  kubectl net openssl my-pod s_client -connect example.com:443

  # Test TLS with explicit SNI (-servername) and display full certificate chain (-showcerts):
  kubectl net openssl -n production my-pod s_client -connect api.internal:443 -servername api.example.com -showcerts

  # Non-interactive certificate expiry/subject check via pipe:
  echo | kubectl net openssl my-pod s_client -connect example.com:443 -servername example.com 2>/dev/null | openssl x509 -noout -subject -issuer -dates

  # Verify specific TLS protocol version (e.g., TLS 1.3):
  kubectl net openssl my-pod s_client -connect example.com:443 -tls1_3

  # Test SMTP STARTTLS connectivity:
  kubectl net openssl -n default my-pod s_client -starttls smtp -connect mail.internal:587

  # Check openssl version inside debug container:
  kubectl net openssl my-pod version`,
	DisableFlagParsing: true,
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return completePrePodArgs(args, toComplete, nil)
	},
	RunE: func(cmd *cobra.Command, rawArgs []string) error {
		opts, showHelp, err := parseOpensslArgs(rawArgs, defaultCommonFlags())
		if err != nil {
			return err
		}
		if showHelp {
			return cmd.Help()
		}

		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()

		clientCtx, err := k8s.NewClientContext(opts.flags.kubeconfig, opts.flags.kubeContext, opts.flags.namespace)
		if err != nil {
			return fmt.Errorf("failed to configure kubernetes client: %w", err)
		}

		pod, err := clientCtx.GetPod(ctx, opts.podName)
		if err != nil {
			return err
		}

		resolvedContainer, err := k8s.FindTargetContainer(pod, opts.flags.containerName)
		if err != nil {
			return err
		}

		finalOpensslCmd := append([]string{"openssl"}, opts.opensslArgs...)
		fmt.Fprintf(os.Stderr, "==> Executing in pod '%s' (namespace: %s, container: %s): %s\n",
			opts.podName, clientCtx.Namespace, resolvedContainer, strings.Join(finalOpensslCmd, " "))

		useTTY := term.IsTerminal(int(os.Stdin.Fd())) &&
			term.IsTerminal(int(os.Stdout.Fd()))

		var stderrWriter io.Writer = os.Stderr
		if useTTY {
			stderrWriter = nil
		}

		return clientCtx.RunInEphemeral(
			ctx,
			opts.podName,
			resolvedContainer,
			opts.flags.resolveDebugImage(k8s.DefaultDebugImage),
			"openssl",
			finalOpensslCmd,
			os.Stdin,
			os.Stdout,
			stderrWriter,
			useTTY,
			os.Stderr,
		)
	},
}

func parseOpensslArgs(rawArgs []string, defaults commonFlags) (opensslOptions, bool, error) {
	flags, podName, postPodArgs, showHelp, err := parsePrePodArgs(rawArgs, defaults, opensslUsage, nil)
	if err != nil || showHelp {
		return opensslOptions{}, showHelp, err
	}

	if len(postPodArgs) == 0 {
		return opensslOptions{}, false, fmt.Errorf("openssl subcommand or arguments are required after POD_NAME. Example: kubectl net openssl %s s_client -connect example.com:443", podName)
	}

	return opensslOptions{
		flags:       flags,
		podName:     podName,
		opensslArgs: postPodArgs,
	}, false, nil
}

func init() {
	RootCmd.AddCommand(opensslCmd)
}
