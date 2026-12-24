/*
Copyright © 2026 Eduardo Zaffari Monteiro <eduardozaffarimonteiro@gmail.com>
*/
package cmd

import (
	"fmt"
	"net"
	"os"

	"github.com/spf13/cobra"
)

var mac string

func wake_on_lan() error {
	addr, err := net.ResolveUDPAddr("udp4", "255.255.255.255:9")
	if err != nil {
		return err
	}

	conn, err := net.DialUDP("udp4", nil, addr)
	if err != nil {
		return err
	}
	defer conn.Close()

	hw, err := net.ParseMAC(mac)
	if err != nil {
		return err
	}

	if len(hw) != 6 {
		return fmt.Errorf("expected 6-byte MAC address, got %d bytes", len(hw))
	}

	var packet [102]byte

	for i := range 6 {
		packet[i] = 0xFF
	}

	for i := range 16 {
		offset := 6 + i*6
		copy(packet[offset:offset+6], hw)
	}
	_, err = conn.Write(packet[:])
	if err != nil {
		return err
	}

	return nil
}

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "wol",
	Short: "wake on lan",
	Long:  `wol is a command line tool for sending a broadcast magic packet to turn on a computer in the local network`,
	// Uncomment the following line if your bare application
	// has an action associated with it:
	RunE: func(cmd *cobra.Command, args []string) error {
		return wake_on_lan()
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.

	// rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.wol.yaml)")

	// Cobra also supports local flags, which will only run
	// when this action is called directly.
	rootCmd.Flags().StringVar(&mac, "mac", "", "MAC Address of the machine you want to wake")
	rootCmd.MarkFlagRequired("mac")

}
