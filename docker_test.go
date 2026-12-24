package manual_connections_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/onsi/gomega/gbytes"
	"github.com/onsi/gomega/gexec"
)

var _ = Describe("Docker Manual Connections", func() {
	It("should fail when password is not provided", func(ctx context.Context) {
		cmd := exec.CommandContext(ctx, "docker", "run", "--rm", image)

		ses, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)

		Expect(err).NotTo(HaveOccurred())
		Eventually(ses, "10s").Should(gexec.Exit(1))
		Expect(ses.Out).To(gbytes.Say("Please set the PIA_PASS environment variable"))
	})

	It("should not print the PIA_TOKEN", Pending, func(ctx context.Context) {
		cmd := exec.CommandContext(ctx, "docker", "run", "--rm",
			"--env", fmt.Sprintf("PIA_PASS=%s", piaPass),
			"--env", fmt.Sprintf("PIA_USER=%s", piaUser),
			image,
		)

		ses, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)

		Expect(err).NotTo(HaveOccurred())
		Eventually(ses, "15s").Should(gexec.Exit(0))
		Expect(ses.Out).NotTo(gbytes.Say(`PIA_TOKEN=(?:[A-Za-z0-9+/]{4})*(?:[A-Za-z0-9+/]{2}==|[A-Za-z0-9+/]{3}=)?`))
	})

	It("should write the server hostname beside the WireGuard config", func(ctx context.Context) {
		bin, out := GinkgoT().TempDir(), GinkgoT().TempDir()
		fakeCurl := `#!/bin/sh
echo '{"status":"OK","peer_ip":"10.0.0.2","server_key":"key","server_port":1337}'
`
		Expect(os.WriteFile(filepath.Join(bin, "curl"), []byte(fakeCurl), 0o755)).To(Succeed())

		cmd := exec.CommandContext(ctx, "docker", "run", "--rm",
			"--volume", bin+":/fake:ro",
			"--volume", out+":/vpn",
			"--entrypoint", "bash",
			"--env", "PIA_TOKEN=token",
			"--env", "PIA_CONNECT=false",
			"--env", "PIA_CONF_PATH=/vpn/wg0.conf",
			"--env", "WG_SERVER_IP=192.0.2.1",
			"--env", "WG_HOSTNAME=toronto401",
			image, "-c", "PATH=/fake:$PATH ./connect_to_wireguard_with_token.sh",
		)

		ses, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)

		Expect(err).NotTo(HaveOccurred())
		Eventually(ses, "10s").Should(gexec.Exit(0))
		Expect(filepath.Join(out, "wg0.conf")).To(BeAnExistingFile())
		Expect(os.ReadFile(filepath.Join(out, "hostname"))).To(Equal([]byte("toronto401\n")))
	})

	It("should fail when PIA refuses the login", func(ctx context.Context) {
		bin := GinkgoT().TempDir()
		fakeCurl := `#!/bin/sh
echo '{"status":"error","code":"too_many_attempts","message":"Try again later."}'
`
		Expect(os.WriteFile(filepath.Join(bin, "curl"), []byte(fakeCurl), 0o755)).To(Succeed())

		cmd := exec.CommandContext(ctx, "docker", "run", "--rm",
			"--volume", bin+":/fake:ro",
			"--entrypoint", "bash",
			"--env", "PIA_USER=p0000000",
			"--env", "PIA_PASS=password",
			image, "-c", "PATH=/fake:$PATH ./entrypoint.sh",
		)

		ses, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)

		Expect(err).NotTo(HaveOccurred())
		Eventually(ses, "10s").Should(gexec.Exit())
		Expect(ses.ExitCode()).NotTo(BeZero())
		Expect(ses.Out).To(gbytes.Say("too_many_attempts"))
		Expect(ses.Out).NotTo(gbytes.Say("PIA_TOKEN"))
	})

	It("should fail when the WireGuard server refuses the key", func(ctx context.Context) {
		bin := GinkgoT().TempDir()
		// get_region.sh rejects a server list shorter than 1000 characters.
		fakeCurl := `#!/bin/sh
case "$*" in
*serverlist*)
	printf '{"regions":[{"id":"ca_toronto","name":"CA Toronto%0990d","servers":{"wg":[{"ip":"192.0.2.1","cn":"toronto401"}]}}]}\n' 0 ;;
*addKey*)
	echo '{"status":"ERROR"}' ;;
esac
`
		Expect(os.WriteFile(filepath.Join(bin, "curl"), []byte(fakeCurl), 0o755)).To(Succeed())

		cmd := exec.CommandContext(ctx, "docker", "run", "--rm",
			"--volume", bin+":/fake:ro",
			"--entrypoint", "bash",
			"--env", "PIA_TOKEN=token",
			"--env", "PIA_CONNECT=false",
			"--env", "PREFERRED_REGION=ca_toronto",
			"--env", "VPN_PROTOCOL=wireguard",
			image, "-c", "PATH=/fake:$PATH ./get_region.sh",
		)

		ses, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)

		Expect(err).NotTo(HaveOccurred())
		Eventually(ses, "10s").Should(gexec.Exit())
		Expect(ses.Err).To(gbytes.Say("Server did not return OK"))
		Expect(ses.ExitCode()).NotTo(BeZero())
	})
})
