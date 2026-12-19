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
		fakeCurl := "#!/bin/sh\necho '{\"status\":\"OK\",\"peer_ip\":\"10.0.0.2\",\"server_key\":\"key\",\"server_port\":1337}'\n"
		Expect(os.WriteFile(filepath.Join(bin, "curl"), []byte(fakeCurl), 0o755)).To(Succeed())

		cmd := exec.CommandContext(ctx, "docker", "run", "--rm",
			"--volume", bin+":/fake:ro",
			"--volume", out+":/vpn",
			"--env", "PATH=/fake:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin",
			"--env", "PIA_TOKEN=token",
			"--env", "PIA_CONNECT=false",
			"--env", "PIA_CONF_PATH=/vpn/wg0.conf",
			"--env", "WG_SERVER_IP=192.0.2.1",
			"--env", "WG_HOSTNAME=toronto401",
			image, "./connect_to_wireguard_with_token.sh",
		)

		ses, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)

		Expect(err).NotTo(HaveOccurred())
		Eventually(ses, "10s").Should(gexec.Exit(0))
		Expect(filepath.Join(out, "wg0.conf")).To(BeAnExistingFile())
		Expect(os.ReadFile(filepath.Join(out, "hostname"))).To(Equal([]byte("toronto401\n")))
	})
})
